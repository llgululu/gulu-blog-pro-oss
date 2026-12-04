package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestColumnPublicDirectoryAndNavigationUseVisibleOrder(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewColumnRepository(db)
	svc := NewColumnService(repo, repository.NewArticleRepository(db))
	ids := make([]primitive.ObjectID, 6)
	for i := range ids {
		ids[i] = primitive.NewObjectID()
	}
	docs := []interface{}{
		bson.M{"_id": ids[0], "title": "A", "slug": "旧文章", "status": "published", "content_md": "DO NOT EXPOSE", "views": int64(7)},
		bson.M{"_id": ids[1], "title": "hidden", "status": "published", "hidden": true},
		bson.M{"_id": ids[2], "title": "C", "slug": "c", "status": "published"},
		bson.M{"_id": ids[3], "title": "draft", "status": "draft"},
		bson.M{"_id": ids[4], "title": "E", "slug": "e", "status": "published", "is_encrypted": true, "password": "DO NOT EXPOSE", "summary": "DO NOT EXPOSE"},
		bson.M{"_id": ids[5], "title": "deleted", "status": "published", "deleted_at": time.Now()},
	}
	if _, err := db.Collection("articles").InsertMany(ctx, docs); err != nil {
		t.Fatal(err)
	}
	c := &model.Column{Name: "教程", Slug: "tutorial", Status: "published", Kind: "tutorial", ArticleIDs: ids}
	if err := repo.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	dir, err := svc.GetPublicDirectory(ctx, "tutorial", 1, 30)
	if err != nil || dir.Total != 3 || len(dir.List) != 3 || dir.List[1].ID != ids[2] || dir.List[2].Position != 3 {
		t.Fatalf("visible order: %+v %v", dir, err)
	}
	nav, err := svc.GetNavigation(ctx, "tutorial", ids[2])
	if err != nil || nav.Position != 2 || nav.Total != 3 || nav.PrevArticle.ID != ids[0] || nav.NextArticle.ID != ids[4] {
		t.Fatalf("navigation: %+v %v", nav, err)
	}
	data, _ := json.Marshal(dir)
	if strings.Contains(string(data), "DO NOT EXPOSE") || strings.Contains(string(data), "hidden") || strings.Contains(string(data), "content") {
		t.Fatalf("private fields leaked: %s", data)
	}
	meta, err := svc.GetPublic(ctx, "tutorial")
	if err != nil || meta.ArticleCount != 3 {
		t.Fatalf("count: %+v %v", meta, err)
	}
	for _, identifier := range []string{"旧文章", ids[0].Hex()} {
		got, err := svc.GetPublicArticleColumns(ctx, identifier)
		if err != nil || len(got) != 1 {
			t.Fatalf("legacy %q: %v %v", identifier, got, err)
		}
	}
	var article bson.M
	_ = db.Collection("articles").FindOne(ctx, bson.M{"_id": ids[0]}).Decode(&article)
	if article["views"] != int64(7) {
		t.Fatalf("column lookup counted a view: %v", article["views"])
	}
	if _, err := svc.GetNavigation(ctx, "tutorial", ids[1]); err == nil {
		t.Fatal("hidden chapter navigable")
	}
}

func TestColumnDirectoryValidationPreservesMissingExistingEntries(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewColumnRepository(db)
	svc := NewColumnService(repo, repository.NewArticleRepository(db))
	missing := primitive.NewObjectID()
	c := &model.Column{Name: "x", Slug: "x", Status: "published", ArticleIDs: []primitive.ObjectID{missing}}
	if err := repo.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	ids := []string{missing.Hex()}
	if _, err := svc.ReplaceDirectory(ctx, c.ID, &model.ReplaceColumnArticlesRequest{ArticleIDs: &ids, Revision: 1}); err != nil {
		t.Fatal(err)
	}
	ids = append(ids, primitive.NewObjectID().Hex())
	if _, err := svc.ReplaceDirectory(ctx, c.ID, &model.ReplaceColumnArticlesRequest{ArticleIDs: &ids, Revision: 2}); err == nil {
		t.Fatal("new missing article accepted")
	}
	ids = []string{missing.Hex(), missing.Hex()}
	if _, err := svc.ReplaceDirectory(ctx, c.ID, &model.ReplaceColumnArticlesRequest{ArticleIDs: &ids, Revision: 2}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := svc.ReplaceDirectory(ctx, c.ID, &model.ReplaceColumnArticlesRequest{Revision: 2}); err == nil {
		t.Fatal("omitted IDs cleared directory")
	}
	admin, err := svc.GetAdminDirectory(ctx, c.ID, 1, 30)
	if err != nil || !admin.List[0].Missing {
		t.Fatalf("missing admin entry: %+v %v", admin, err)
	}
	pub, err := svc.GetPublicDirectory(ctx, "x", 1, 30)
	if err != nil || pub.List == nil || pub.Total != 0 {
		t.Fatalf("missing public entry: %+v %v", pub, err)
	}
}

func TestColumnLifecycleAndNavigationPage(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	r := repository.NewColumnRepository(db)
	s := NewColumnService(r, repository.NewArticleRepository(db))
	c, err := s.Create(ctx, &model.CreateColumnRequest{Name: "  专栏  ", Slug: "tutorial"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "专栏" || c.Status != "draft" || c.Kind != "tutorial" || c.Progress != "ongoing" {
		t.Fatalf("defaults: %+v", c)
	}
	if _, err := s.GetPublic(ctx, "tutorial"); err == nil {
		t.Fatal("draft exposed")
	}
	slug := "changed"
	if _, err := s.Update(ctx, c.ID, &model.UpdateColumnRequest{Slug: &slug}); err == nil {
		t.Fatal("immutable slug changed")
	}
	status := "published"
	if _, err := s.Update(ctx, c.ID, &model.UpdateColumnRequest{ColumnMetadataPatch: model.ColumnMetadataPatch{Status: &status}}); err != nil {
		t.Fatal(err)
	}
	ids := []primitive.ObjectID{}
	docs := []interface{}{}
	for i := 0; i < 31; i++ {
		id := primitive.NewObjectID()
		ids = append(ids, id)
		docs = append(docs, bson.M{"_id": id, "title": "chapter", "slug": id.Hex(), "status": "published"})
	}
	if _, err := db.Collection("articles").InsertMany(ctx, docs); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReplaceArticles(ctx, c.ID, 1, ids); err != nil {
		t.Fatal(err)
	}
	nav, err := s.GetNavigation(ctx, "tutorial", ids[30])
	if err != nil || nav.DirectoryPage != 2 || nav.NextArticle != nil || nav.Position != 31 {
		t.Fatalf("last page: %+v %v", nav, err)
	}
	if err := s.Delete(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	count, _ := db.Collection("articles").CountDocuments(ctx, bson.M{})
	if count != 31 {
		t.Fatal("deleting column deleted articles")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := s.ListPublic(cancelled, model.ColumnQuery{Page: 1, PageSize: 10}); err == nil {
		t.Fatal("database failure disguised as empty success")
	}
	_, err = s.Create(ctx, &model.CreateColumnRequest{Name: " "})
	if e, ok := err.(*response.AppError); !ok || e.HTTPStatus != 400 {
		t.Fatalf("blank name: %v", err)
	}
}

// Simulate another editor appending immediately after this request's atomic write.
type appendAfterReplaceStore struct {
	ColumnStore
	articleID primitive.ObjectID
}

func (s appendAfterReplaceStore) ReplaceArticles(ctx context.Context, id primitive.ObjectID, revision int64, ids []primitive.ObjectID) (*model.Column, error) {
	saved, err := s.ColumnStore.ReplaceArticles(ctx, id, revision, ids)
	if err != nil {
		return nil, err
	}
	if _, err := s.ColumnStore.SetMembership(ctx, id, s.articleID, true); err != nil {
		return nil, err
	}
	return saved, nil
}

func TestColumnDirectorySaveResponseUsesAtomicSnapshot(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewColumnRepository(db)
	ids := []primitive.ObjectID{primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()}
	for _, id := range ids {
		if _, err := db.Collection("articles").InsertOne(ctx, bson.M{"_id": id, "title": "chapter", "status": "published"}); err != nil {
			t.Fatal(err)
		}
	}
	c := &model.Column{Name: "concurrency", Slug: "concurrency", ArticleIDs: ids[:1]}
	if err := repo.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	svc := NewColumnService(appendAfterReplaceStore{ColumnStore: repo, articleID: ids[2]}, repository.NewArticleRepository(db))
	requested := []string{ids[1].Hex(), ids[0].Hex()}
	saved, err := svc.ReplaceDirectory(ctx, c.ID, &model.ReplaceColumnArticlesRequest{ArticleIDs: &requested, Revision: 1})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 2 || len(saved.ArticleIDs) != 2 || saved.ArticleIDs[0] != ids[1] {
		t.Fatalf("save response must represent its own atomic write, not a later editor's version: %+v", saved)
	}
	_, err = repo.ReplaceArticles(ctx, c.ID, saved.Revision, ids[:2])
	if err != repository.ErrColumnRevisionConflict {
		t.Fatalf("subsequent overwrite: %v", err)
	}
	latest, err := repo.FindByID(ctx, c.ID)
	if err != nil || len(latest.ArticleIDs) != 3 {
		t.Fatalf("concurrent chapter lost: %+v %v", latest, err)
	}
}

func TestColumnCreatePersistsInitialDirectoryAtomically(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewColumnRepository(db)
	svc := NewColumnService(repo, repository.NewArticleRepository(db))
	ids := []primitive.ObjectID{primitive.NewObjectID(), primitive.NewObjectID()}
	for _, id := range ids {
		if _, err := db.Collection("articles").InsertOne(ctx, bson.M{"_id": id, "title": "chapter", "status": "published"}); err != nil {
			t.Fatal(err)
		}
	}
	created, err := svc.Create(ctx, &model.CreateColumnRequest{Name: "Markdown 专栏", Description: "## 学习路线\n\n**从入门到实践**", ArticleIDs: []string{ids[1].Hex(), ids[0].Hex()}})
	if err != nil {
		t.Fatal(err)
	}
	stored, err := repo.FindByID(ctx, created.ID)
	if err != nil || stored.Revision != 1 || len(stored.ArticleIDs) != 2 || stored.ArticleIDs[0] != ids[1] || stored.DescriptionFormat != "markdown" || created.DescriptionFormat != "markdown" {
		t.Fatalf("initial state: %+v %+v %v", stored, created, err)
	}
	for _, bad := range [][]string{{ids[0].Hex(), ids[0].Hex()}, {primitive.NewObjectID().Hex()}, {"bad-id"}} {
		if _, err := svc.Create(ctx, &model.CreateColumnRequest{Name: "invalid", ArticleIDs: bad}); err == nil {
			t.Fatalf("invalid initial directory accepted: %v", bad)
		}
	}
	count, err := db.Collection("columns").CountDocuments(ctx, bson.M{})
	if err != nil || count != 1 {
		t.Fatalf("failed validation created partial columns: %d %v", count, err)
	}
	legacy := &model.Column{Name: "legacy", Slug: "legacy", Description: "literal * and #", Status: "published"}
	if err := repo.Create(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	public, err := svc.GetPublic(ctx, "legacy")
	if err != nil || public.DescriptionFormat != "text" || public.Description != legacy.Description {
		t.Fatalf("legacy description changed: %+v %v", public, err)
	}
	format := "markdown"
	description := "## 新介绍"
	updated, err := svc.Update(ctx, legacy.ID, &model.UpdateColumnRequest{ColumnMetadataPatch: model.ColumnMetadataPatch{Description: &description, DescriptionFormat: &format}})
	if err != nil || updated.DescriptionFormat != "markdown" || updated.Description != description {
		t.Fatalf("format edit: %+v %v", updated, err)
	}
	badFormat := "html"
	if _, err := svc.Update(ctx, legacy.ID, &model.UpdateColumnRequest{ColumnMetadataPatch: model.ColumnMetadataPatch{DescriptionFormat: &badFormat}}); err == nil {
		t.Fatal("unsafe format accepted")
	}
}

type columnStoreWithoutPostCreateRead struct{ ColumnStore }

func (s columnStoreWithoutPostCreateRead) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Column, error) {
	return nil, context.DeadlineExceeded
}
func TestColumnCreateRespondsFromInsertedSnapshot(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewColumnRepository(db)
	svc := NewColumnService(columnStoreWithoutPostCreateRead{repo}, repository.NewArticleRepository(db))
	created, err := svc.Create(ctx, &model.CreateColumnRequest{Name: "created"})
	if err != nil || created == nil || created.ID.IsZero() || created.Revision != 1 {
		t.Fatalf("post-insert read turned success into error: %+v %v", created, err)
	}
	count, err := db.Collection("columns").CountDocuments(ctx, bson.M{})
	if err != nil || count != 1 {
		t.Fatalf("stored create: %d %v", count, err)
	}
}
