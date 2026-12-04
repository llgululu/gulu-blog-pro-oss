package repository

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestColumnsLegacyEmptyDatabase(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	r := NewColumnRepository(db)
	got, total, err := r.List(ctx, model.ColumnQuery{Page: 1, PageSize: 10})
	if err != nil || got == nil || len(got) != 0 || total != 0 {
		t.Fatalf("empty old database: %v %d %v", got, total, err)
	}
	if err := database.CreateColumnIndexes(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := database.CreateColumnIndexes(ctx, db); err != nil {
		t.Fatal(err)
	}
}

func TestColumnMembershipIsIdempotentAndIndependent(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	r := NewColumnRepository(db)
	a, b := primitive.NewObjectID(), primitive.NewObjectID()
	first := &model.Column{Name: "first", Slug: "first", Status: "published", ArticleIDs: []primitive.ObjectID{a, b}, Revision: 1}
	second := &model.Column{Name: "second", Slug: "second", Status: "published", ArticleIDs: []primitive.ObjectID{b, a}, Revision: 1}
	for _, c := range []*model.Column{first, second} {
		if err := r.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.SetMembership(ctx, first.ID, a, true)
	if err != nil || !reflect.DeepEqual(got.ArticleIDs, []primitive.ObjectID{a, b}) || got.Revision != 1 {
		t.Fatalf("idempotent add moved article: %+v %v", got, err)
	}
	other, err := r.FindByID(ctx, second.ID)
	if err != nil || !reflect.DeepEqual(other.ArticleIDs, []primitive.ObjectID{b, a}) {
		t.Fatalf("other order changed: %+v %v", other, err)
	}
	found, err := r.FindByArticle(ctx, a, true)
	if err != nil || len(found) != 2 {
		t.Fatalf("reverse memberships: %v %v", found, err)
	}
}

func TestColumnReorderRejectsConcurrentAppend(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	r := NewColumnRepository(db)
	a, b, c := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	col := &model.Column{Name: "column", Slug: "column", ArticleIDs: []primitive.ObjectID{a, b}, Revision: 1}
	if err := r.Create(ctx, col); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetMembership(ctx, col.ID, c, true); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReplaceArticles(ctx, col.ID, 1, []primitive.ObjectID{b, a}); !errors.Is(err, ErrColumnRevisionConflict) {
		t.Fatalf("stale reorder accepted: %v", err)
	}
	got, err := r.FindByID(ctx, col.ID)
	if err != nil || !reflect.DeepEqual(got.ArticleIDs, []primitive.ObjectID{a, b, c}) {
		t.Fatalf("append lost: %+v %v", got, err)
	}
	got, err = r.ReplaceArticles(ctx, col.ID, got.Revision, []primitive.ObjectID{c, b, a})
	if err != nil || !reflect.DeepEqual(got.ArticleIDs, []primitive.ObjectID{c, b, a}) {
		t.Fatalf("fresh reorder: %+v %v", got, err)
	}
}

func TestColumnDirectoryRejectsOversizedDocument(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	r := NewColumnRepository(db)
	col := &model.Column{Name: "large", Slug: "large", Description: strings.Repeat("x", 17*1024*1024)}
	if err := r.Create(ctx, col); !errors.Is(err, ErrColumnTooLarge) {
		t.Fatalf("oversize create: %v", err)
	}
	count, err := db.Collection("columns").CountDocuments(ctx, bson.M{})
	if err != nil || count != 0 {
		t.Fatalf("oversize wrote data: %d %v", count, err)
	}
}

func TestColumnArticleProjectionHonorsLegacyVisibility(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	a, b := primitive.NewObjectID(), primitive.NewObjectID()
	_, err := db.Collection(model.ArticleCollection).InsertMany(ctx, []interface{}{
		bson.M{"_id": a, "title": "old", "slug": "旧链接", "status": "published", "content_md": "secret", "password": "secret"},
		bson.M{"_id": b, "title": "hidden", "slug": "hidden", "status": "published", "hidden": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewArticleRepository(db).LoadColumnArticles(ctx, []primitive.ObjectID{a, b}, true)
	if err != nil || len(got) != 1 || got[0].ID != a {
		t.Fatalf("legacy visibility: %v %v", got, err)
	}
}

func TestColumnMetadataDoesNotInvalidateDirectoryRevision(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	r := NewColumnRepository(db)
	a, b := primitive.NewObjectID(), primitive.NewObjectID()
	c := &model.Column{Name: "old", Slug: "stable", ArticleIDs: []primitive.ObjectID{a, b}, Revision: 1}
	if err := r.Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	name := "renamed"
	if _, err := r.UpdateMetadata(ctx, c.ID, model.ColumnMetadataPatch{Name: &name}); err != nil {
		t.Fatal(err)
	}
	got, err := r.ReplaceArticles(ctx, c.ID, 1, []primitive.ObjectID{b, a})
	if err != nil || got.Name != "renamed" {
		t.Fatalf("metadata save invalidated independent directory: %+v %v", got, err)
	}
}
