package service

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BackupManifest struct {
	ExcludedCollections []string `json:"excluded_collections,omitempty"`
 Version      string    `json:"version"`
	Timestamp    time.Time `json:"timestamp"`
	Collections  []string  `json:"collections"`
	IncludeFiles bool      `json:"include_files"`
	StorageType  string    `json:"storage_type"`
	FileCount    int       `json:"file_count"`
}

var allCollections = []string{
	"users", "articles", "categories", "tags", "comments",
	"site_config", "nav_menus", "media", "columns",
	"pipelines", "pipeline_logs",
	"statistics_daily", "access_logs", "login_logs",
}

var analyticsCollections = map[string]bool{
	"statistics_daily": true,
	"access_logs":      true,
	"login_logs":       true,
}

type BackupService struct {
	db            *mongo.Database
	uploadDir     string
	configService *SiteConfigService
}

func NewBackupService(db *mongo.Database, uploadDir string, configService *SiteConfigService) *BackupService {
	return &BackupService{db: db, uploadDir: uploadDir, configService: configService}
}

// ExportToWriter streams a complete backup as tar.gz to w.
func (s *BackupService) ExportToWriter(ctx context.Context, w io.Writer, includeUploads, includeAnalytics bool) error {
	gw := gzip.NewWriter(w)
	defer gw.Close()
	tw := tar.NewWriter(gw)
	defer tw.Close()

	// Determine which collections to export
	collections := make([]string, 0, len(allCollections))
	for _, c := range allCollections {
		if !backupCollectionAllowed(c) {
			continue
		}
		if !includeAnalytics && analyticsCollections[c] {
			continue
		}
		collections = append(collections, c)
	}

	storageType := "local"
	if configs, err := s.configService.GetAll(ctx); err == nil && configs["image_storage_type"] == "s3" {
		storageType = "s3"
	}

	// 1. Write manifest
	manifest := BackupManifest{
		Version:      "1.0",
 ExcludedCollections: []string{"ai_config"},
		Timestamp:    time.Now(),
		Collections:  collections,
		IncludeFiles: includeUploads,
		StorageType:  storageType,
	}
	manifestData, _ := json.MarshalIndent(manifest, "", "  ")
	if err := writeTarEntry(tw, "backup.json", manifestData); err != nil {
		return err
	}

	// 2. Export each collection
	for _, collName := range collections {
		coll := s.db.Collection(collName)
		cursor, err := coll.Find(ctx, bson.M{})
		if err != nil {
			return fmt.Errorf("find %s: %w", collName, err)
		}

		var docs []json.RawMessage
		for cursor.Next(ctx) {
			var raw bson.Raw
			if err := cursor.Decode(&raw); err != nil {
				continue
			}
			extJSON, err := bson.MarshalExtJSON(raw, true, false)
			if err != nil {
				continue
			}
			docs = append(docs, extJSON)
		}
		cursor.Close(ctx)

		if docs == nil {
			docs = []json.RawMessage{}
		}
		data, _ := json.MarshalIndent(docs, "", "  ")
		if err := writeTarEntry(tw, "data/"+collName+".json", data); err != nil {
			return err
		}
	}

	// 3. Include uploaded files (local storage only)
	if includeUploads && storageType == "local" {
		fileCount, err := s.addLocalFiles(tw)
		if err != nil {
			return err
		}
		manifest.FileCount = fileCount
	}

	return nil
}

func (s *BackupService) addLocalFiles(tw *tar.Writer) (int, error) {
	count := 0
	err := filepath.Walk(s.uploadDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(s.uploadDir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := writeTarEntry(tw, "files/"+filepath.ToSlash(rel), data); err != nil {
			return err
		}
		count++
		return nil
	})
	return count, err
}

type RestoreResult struct {
	CollectionsRestored int      `json:"collections_restored"`
	DocumentsRestored   int      `json:"documents_restored"`
	FilesRestored       int      `json:"files_restored"`
	Errors              []string `json:"errors"`
}

// ImportFromReader restores from a tar.gz backup stream.
func (s *BackupService) ImportFromReader(ctx context.Context, r io.Reader, mode string) (*RestoreResult, error) {
	source, scope, err := prepareColumnRestoreArchive(r)
	if err != nil { return nil, err }
	defer func() { source.Close(); os.Remove(source.Name()) }()
	gr, err := gzip.NewReader(source)
	if err != nil {
		return nil, fmt.Errorf("invalid gzip: %w", err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)

	// Initialise Errors as a non-nil slice so it serialises to a JSON [] (not
	// null) on success — the frontend reads result.errors.length directly.
	result := &RestoreResult{Errors: []string{}}
	articleRestoreOK := false

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return result, fmt.Errorf("read tar: %w", err)
		}

		var buf bytes.Buffer
		if _, err := io.Copy(&buf, tr); err != nil {
			return result, fmt.Errorf("read %s: %w", hdr.Name, err)
		}

		switch {
		case hdr.Name == "backup.json":
			continue

		case len(hdr.Name) > 5 && hdr.Name[:5] == "data/":
			collName := hdr.Name[5 : len(hdr.Name)-5] // strip "data/" prefix and ".json" suffix
			if !backupCollectionAllowed(collName) {
				continue
			}
			count, errs := s.restoreCollection(ctx, collName, buf.Bytes(), mode)
			if collName == "articles" { articleRestoreOK = len(errs) == 0 }
			result.CollectionsRestored++
			result.DocumentsRestored += count
			result.Errors = append(result.Errors, errs...)

		case len(hdr.Name) > 6 && hdr.Name[:6] == "files/":
			filename := hdr.Name[6:]
			if err := s.restoreFile(filename, buf.Bytes()); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("file %s: %v", filename, err))
			} else {
				result.FilesRestored++
			}
		}
	}

	if mode == "replace" && scope.HasArticles && !scope.HasColumns && articleRestoreOK {
		if err := s.clearColumnsAfterLegacyRestore(ctx); err != nil {
			result.Errors = append(result.Errors, err.Error())
		}
	}
	return result, nil
}

func (s *BackupService) restoreCollection(ctx context.Context, collName string, data []byte, mode string) (int, []string) {
	if collName == "columns" { return s.restoreColumnCollection(ctx, data, mode) }
	var rawDocs []json.RawMessage
	if err := json.Unmarshal(data, &rawDocs); err != nil {
		return 0, []string{fmt.Sprintf("parse %s: %v", collName, err)}
	}

	coll := s.db.Collection(collName)

	if mode == "replace" {
		if err := coll.Drop(ctx); err != nil { return 0, []string{fmt.Sprintf("drop %s: %v", collName, err)} }
	}

	var docs []interface{}
	var errors []string
	for _, raw := range rawDocs {
		var bsonDoc bson.M
		err := bson.UnmarshalExtJSON(raw, true, &bsonDoc)
		if err != nil {
			errors = append(errors, fmt.Sprintf("unmarshal %s doc: %v", collName, err))
			continue
		}
		docs = append(docs, bsonDoc)
	}

	if len(docs) > 0 {
		_, err := coll.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
		if err != nil {
			if bulkErr, ok := err.(mongo.BulkWriteException); ok {
				for _, writeErr := range bulkErr.WriteErrors {
					if writeErr.Code != 11000 { // skip duplicate key errors
						errors = append(errors, writeErr.Message)
					}
				}
			} else { errors = append(errors, fmt.Sprintf("restore %s: %v", collName, err)) }
		}
	}

	return len(docs), errors
}

func (s *BackupService) restoreFile(filename string, data []byte) error {
	path := filepath.Join(s.uploadDir, filename)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func writeTarEntry(tw *tar.Writer, name string, data []byte) error {
	hdr := &tar.Header{
		Name: name,
		Size: int64(len(data)),
		Mode: 0o644,
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}

// GetStatus returns backup capability info.
func (s *BackupService) GetStatus(ctx context.Context) map[string]interface{} {
	storageType := "local"
	if configs, err := s.configService.GetAll(ctx); err == nil && configs["image_storage_type"] == "s3" {
		storageType = "s3"
	}
	return map[string]interface{}{
		"storage_type": storageType,
		"upload_dir":   s.uploadDir,
		"collections":  allCollections,
	}
}

// Restore accepts only collections owned by the backup contract. Private AI configuration is never imported.
func backupCollectionAllowed(name string) bool {
 if name == "ai_config" { return false }
 for _, allowed := range allCollections { if name == allowed { return true } }
 return false
}
