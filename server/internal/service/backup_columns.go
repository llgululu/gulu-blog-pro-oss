package service

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type columnRestoreScope struct{ HasArticles, HasColumns bool }

func (s *BackupService) clearColumnsAfterLegacyRestore(ctx context.Context) error {
	if err := database.CreateColumnIndexes(ctx, s.db); err != nil {
		return fmt.Errorf("column indexes: %w", err)
	}
	_, err := s.db.Collection(model.ColumnCollection).DeleteMany(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("clear columns after legacy restore: %w", err)
	}
	return nil
}

// Validate the entire compressed archive before any destructive restore step.
// Membership cleanup relies on actual entries, never on a newer export manifest.
func prepareColumnRestoreArchive(r io.Reader) (file *os.File, scope columnRestoreScope, err error) {
	file, err = os.CreateTemp("", "gulu-column-restore-*")
	if err != nil {
		return nil, scope, err
	}
	success := false
	defer func(temp *os.File) {
		if !success {
			temp.Close()
			os.Remove(temp.Name())
		}
	}(file)
	if _, err = io.Copy(file, r); err != nil {
		return nil, scope, err
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, scope, err
	}
	gr, e := gzip.NewReader(file)
	if e != nil {
		return nil, scope, fmt.Errorf("invalid gzip: %w", e)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	seen := map[string]bool{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, scope, fmt.Errorf("invalid tar: %w", e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			return nil, scope, fmt.Errorf("unsupported archive entry %q", h.Name)
		}
		if path.Clean(h.Name) != h.Name || strings.HasPrefix(h.Name, "/") || strings.Contains(h.Name, "\\") {
			return nil, scope, fmt.Errorf("invalid archive path %q", h.Name)
		}
		if seen[h.Name] {
			return nil, scope, fmt.Errorf("duplicate archive entry %q", h.Name)
		}
		seen[h.Name] = true
		switch {
		case h.Name == "backup.json":
		case strings.HasPrefix(h.Name, "data/") && strings.HasSuffix(h.Name, ".json"):
			name := strings.TrimSuffix(strings.TrimPrefix(h.Name, "data/"), ".json")
			if name == "" || strings.Contains(name, "/") {
				return nil, scope, fmt.Errorf("invalid collection entry %q", h.Name)
			}
			if name == "articles" {
				scope.HasArticles = true
			}
			if name == "columns" {
				scope.HasColumns = true
			}
		case strings.HasPrefix(h.Name, "files/") && len(h.Name) > 6:
		default:
			return nil, scope, fmt.Errorf("unrecognized archive entry %q", h.Name)
		}
		if _, e = io.Copy(io.Discard, tr); e != nil {
			return nil, scope, e
		}
	}
	// tar EOF precedes gzip's trailer. Draining verifies CRC and compressed size.
	if _, err = io.Copy(io.Discard, gr); err != nil {
		return nil, scope, fmt.Errorf("invalid gzip trailer: %w", err)
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, scope, err
	}
	success = true
	return file, scope, nil
}

func (s *BackupService) restoreColumnCollection(ctx context.Context, data []byte, mode string) (int, []string) {
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return 0, []string{fmt.Sprintf("parse columns: %v", err)}
	}
	if rows == nil {
		return 0, []string{"parse columns: expected a JSON array"}
	}
	docs := make([]bson.M, 0, len(rows))
	for _, row := range rows {
		var doc bson.M
		if err := bson.UnmarshalExtJSON(row, true, &doc); err != nil {
			return 0, []string{fmt.Sprintf("parse column: %v", err)}
		}
		encoded, err := bson.Marshal(doc)
		if err != nil {
			return 0, []string{err.Error()}
		}
		var col model.Column
		if err = bson.Unmarshal(encoded, &col); err != nil || col.ID.IsZero() || col.Slug == "" {
			return 0, []string{"invalid column document in backup"}
		}
		docs = append(docs, doc)
	}
	if err := database.CreateColumnIndexes(ctx, s.db); err != nil {
		return 0, []string{fmt.Sprintf("column indexes: %v", err)}
	}
	coll := s.db.Collection(model.ColumnCollection)
	if mode == "replace" {
		if _, err := coll.DeleteMany(ctx, bson.M{}); err != nil {
			return 0, []string{fmt.Sprintf("clear columns: %v", err)}
		}
	}
	count := 0
	errs := []string{}
	for _, doc := range docs {
		if mode == "merge" {
			exists, err := coll.CountDocuments(ctx, bson.M{"_id": doc["_id"]})
			if err != nil {
				errs = append(errs, fmt.Sprintf("read column: %v", err))
				continue
			}
			if exists > 0 {
				continue
			}
		}
		if _, err := coll.InsertOne(ctx, doc); err != nil {
			if mongo.IsDuplicateKeyError(err) {
				errs = append(errs, "column restore conflict: duplicate ID or Slug")
			} else {
				errs = append(errs, fmt.Sprintf("restore column: %v", err))
			}
			continue
		}
		count++
	}
	return count, errs
}
