package service

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type columnArchiveEntry struct{ name, body string }

func columnArchive(t *testing.T, entries ...columnArchiveEntry) []byte {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		if err := writeTarEntry(tw, e.name, []byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestColumnOldBackupCompatibilityModes(t *testing.T) {
	cases := []struct {
		name, mode string
		entries    []columnArchiveEntry
		wantCount  int64
		wantErrors bool
	}{
		{"merge old", "merge", []columnArchiveEntry{{"data/articles.json", "[]"}}, 1, false},
		{"replace old empty articles", "replace", []columnArchiveEntry{{"data/articles.json", "[]"}}, 0, false},
		{"without articles or columns", "replace", []columnArchiveEntry{{"data/tags.json", "[]"}}, 1, false},
		{"explicit empty columns merge", "merge", []columnArchiveEntry{{"data/columns.json", "[]"}}, 1, false},
		{"explicit empty columns replace", "replace", []columnArchiveEntry{{"data/columns.json", "[]"}}, 0, false},
		{"failed article restore", "replace", []columnArchiveEntry{{"data/articles.json", "bad-json"}}, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, db := testutil.Mongo(t)
			col := &model.Column{Name: "original", Slug: "original", Description: "## 介绍\n\n**保留原文**", DescriptionFormat: "markdown", ArticleIDs: []primitive.ObjectID{primitive.NewObjectID()}}
			if err := repository.NewColumnRepository(db).Create(ctx, col); err != nil {
				t.Fatal(err)
			}
			if err := database.CreateColumnIndexes(ctx, db); err != nil {
				t.Fatal(err)
			}
			s := NewBackupService(db, t.TempDir(), NewSiteConfigService(repository.NewSiteConfigRepository(db)))
			result, err := s.ImportFromReader(ctx, bytes.NewReader(columnArchive(t, tc.entries...)), tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			count, _ := db.Collection("columns").CountDocuments(ctx, bson.M{})
			if count != tc.wantCount || (len(result.Errors) > 0) != tc.wantErrors {
				t.Fatalf("count=%d errors=%v", count, result.Errors)
			}
			indexes, err := db.Collection("columns").Indexes().List(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var entries []bson.M
			if err := indexes.All(ctx, &entries); err != nil {
				t.Fatal(err)
			}
			indexes.Close(ctx)
			if len(entries) < 4 {
				t.Fatalf("restore lost indexes: %v", entries)
			}
		})
	}
}

func TestColumnBackupRoundTripAndMergeConflicts(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewColumnRepository(db)
	col := &model.Column{Name: "original", Slug: "original", Description: "## 介绍\n\n**保留原文**", DescriptionFormat: "markdown", ArticleIDs: []primitive.ObjectID{primitive.NewObjectID(), primitive.NewObjectID()}}
	if err := repo.Create(ctx, col); err != nil {
		t.Fatal(err)
	}
	if err := database.CreateColumnIndexes(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := NewBackupService(db, t.TempDir(), NewSiteConfigService(repository.NewSiteConfigRepository(db)))
	var out bytes.Buffer
	if err := s.ExportToWriter(ctx, &out, false, false); err != nil {
		t.Fatal(err)
	}
	gr, err := gzip.NewReader(bytes.NewReader(out.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	found := false
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Name == "data/columns.json" {
			found = true
			data, _ := io.ReadAll(tr)
			var items []json.RawMessage
			if err := json.Unmarshal(data, &items); err != nil || len(items) != 1 {
				t.Fatalf("export: %s %v", data, err)
			}
		}
	}
	if !found {
		t.Fatal("columns missing from backup")
	}
	data, _ := bson.MarshalExtJSON(col, true, false)
	result, err := s.ImportFromReader(ctx, bytes.NewReader(columnArchive(t, columnArchiveEntry{"data/columns.json", "[" + string(data) + "]"})), "replace")
	if err != nil || len(result.Errors) != 0 {
		t.Fatalf("replace: %+v %v", result, err)
	}
	got, err := repo.FindByID(ctx, col.ID)
	if err != nil || len(got.ArticleIDs) != 2 || got.ArticleIDs[0] != col.ArticleIDs[0] || got.Description != col.Description || got.DescriptionFormat != col.DescriptionFormat {
		t.Fatalf("roundtrip order: %+v %v", got, err)
	}
	col.Name = "incoming"
	data, _ = bson.MarshalExtJSON(col, true, false)
	result, err = s.ImportFromReader(ctx, bytes.NewReader(columnArchive(t, columnArchiveEntry{"data/columns.json", "[" + string(data) + "]"})), "merge")
	if err != nil || len(result.Errors) != 0 {
		t.Fatalf("same ID merge: %+v %v", result, err)
	}
	got, _ = repo.FindByID(ctx, col.ID)
	if got.Name != "original" {
		t.Fatal("merge overwrote same-ID column")
	}
	col.ID = primitive.NewObjectID()
	data, _ = bson.MarshalExtJSON(col, true, false)
	result, err = s.ImportFromReader(ctx, bytes.NewReader(columnArchive(t, columnArchiveEntry{"data/columns.json", "[" + string(data) + "]"})), "merge")
	if err != nil || len(result.Errors) == 0 {
		t.Fatalf("different ID slug collision hidden: %+v %v", result, err)
	}
}

func TestColumnBrokenArchiveHasNoWritesAndCleansTemporaryFile(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	_, err := db.Collection("articles").InsertOne(ctx, bson.M{"_id": primitive.NewObjectID(), "title": "keep"})
	if err != nil {
		t.Fatal(err)
	}
	s := NewBackupService(db, t.TempDir(), NewSiteConfigService(repository.NewSiteConfigRepository(db)))
	data := columnArchive(t, columnArchiveEntry{"data/articles.json", "[]"})
	data[len(data)-1] ^= 0xff
	if _, err := s.ImportFromReader(ctx, bytes.NewReader(data), "replace"); err == nil {
		t.Fatal("gzip CRC/length error ignored")
	}
	count, _ := db.Collection("articles").CountDocuments(ctx, bson.M{})
	if count != 1 {
		t.Fatal("corrupt archive mutated article snapshot")
	}
	files, _ := filepath.Glob(filepath.Join(tmp, "gulu-column-restore-*"))
	if len(files) != 0 {
		t.Fatalf("temporary files leaked: %v", files)
	}
	_, err = s.ImportFromReader(ctx, bytes.NewReader(columnArchive(t, columnArchiveEntry{"data/tags.json", "[]"})), "merge")
	if err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(tmp)
	if len(entries) != 0 {
		t.Fatalf("successful restore leaked temp files: %v", entries)
	}
}
