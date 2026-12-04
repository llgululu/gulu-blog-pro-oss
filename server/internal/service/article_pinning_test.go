package service

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

// These tests use a fresh database and never read or modify the application's database.
func pinningStore(t *testing.T) (context.Context, *mongo.Collection, *repository.ArticleRepository, *ArticleService) {
	t.Helper()
	uri := os.Getenv("GULU_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set GULU_TEST_MONGO_URI to run MongoDB pinning integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		cancel()
		t.Fatal(err)
	}
	db := client.Database("gulu_pin_test_" + primitive.NewObjectID().Hex())
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := db.Drop(cleanup); err != nil {
			t.Error(err)
		}
		if err := client.Disconnect(cleanup); err != nil {
			t.Error(err)
		}
		cancel()
	})
	repo := repository.NewArticleRepository(db)
	svc := NewArticleService(repo, repository.NewCategoryRepository(db), repository.NewTagRepository(db))
	return ctx, db.Collection(model.ArticleCollection), repo, svc
}

func seedPinArticle(t *testing.T, ctx context.Context, coll *mongo.Collection, title string, isTop bool, created int64, extra bson.M) primitive.ObjectID {
	t.Helper()
	id := primitive.NewObjectID()
	doc := bson.M{"_id": id, "title": title, "slug": title, "status": "published", "is_top": isTop, "created_at": time.Unix(created, 0), "deleted_at": nil, "tags": bson.A{}}
	for k, v := range extra {
		doc[k] = v
	}
	if _, err := coll.InsertOne(ctx, doc); err != nil {
		t.Fatal(err)
	}
	return id
}

func assertPinOrder(t *testing.T, ctx context.Context, repo *repository.ArticleRepository, want ...string) {
	t.Helper()
	admin, _, err := repo.FindAll(ctx, 1, 20, "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	public, _, err := repo.FindPublished(ctx, 1, 20, "", "", "", "newest")
	if err != nil {
		t.Fatal(err)
	}
	for name, list := range map[string][]model.ArticleListResponse{"admin": admin, "public": public} {
		got := make([]string, len(list))
		for i, a := range list {
			got[i] = a.Title
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s order = %v, want %v", name, got, want)
		}
	}
}

func readPinDocument(t *testing.T, ctx context.Context, coll *mongo.Collection, id primitive.ObjectID) bson.M {
	t.Helper()
	var doc bson.M
	if err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestArticlePinOrderWithLegacyDocuments(t *testing.T) {
	ctx, coll, repo, _ := pinningStore(t)
	if err := database.CreateIndexes(ctx, coll.Database()); err != nil {
		t.Fatal(err)
	}
	seedPinArticle(t, ctx, coll, "a", true, 300, nil)
	b := seedPinArticle(t, ctx, coll, "b", true, 200, bson.M{"pinned_at": nil})
	c := seedPinArticle(t, ctx, coll, "c", false, 100, nil)
	seedPinArticle(t, ctx, coll, "d", false, 400, nil)
	assertPinOrder(t, ctx, repo, "a", "b", "d", "c")
	yes, no := true, false
	if err := repo.UpdateStatus(ctx, c, "published", &yes, false); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "c", "a", "b", "d")
	// Republishing an already pinned article must not manufacture a new pin time.
	if err := repo.UpdateStatus(ctx, b, "published", &yes, false); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "c", "a", "b", "d")
	// Clearing a pin must clear its priority, restoring ordinary creation order.
	if err := repo.UpdateStatus(ctx, c, "published", &no, false); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "a", "b", "d", "c")
	if _, exists := readPinDocument(t, ctx, coll, c)["pinned_at"]; exists {
		t.Error("unpin retained pinned_at")
	}
}

func TestEditingPinnedArticlePreservesPinAndPriority(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		t.Run(map[bool]string{true: "legacy_missing_time", false: "timestamped"}[legacy], func(t *testing.T) {
			ctx, coll, _, svc := pinningStore(t)
			extra := bson.M{}
			if !legacy {
				extra["pinned_at"] = time.Unix(800, 0)
			}
			id := seedPinArticle(t, ctx, coll, "a", true, 100, extra)
			before := readPinDocument(t, ctx, coll, id)
			for _, body := range []string{
				`{"title":"$title","content":"$content","status":"published"}`,
				`{"title":"$title","content":"$content","status":"published","is_top":true}`,
			} {
				var req model.UpdateArticleRequest
				if err := json.Unmarshal([]byte(body), &req); err != nil {
					t.Fatal(err)
				}
				if _, err := svc.Update(ctx, id, &req); err != nil {
					t.Fatal(err)
				}
				after := readPinDocument(t, ctx, coll, id)
				if after["is_top"] != true {
					t.Error("ordinary save removed existing pin")
				}
				if !reflect.DeepEqual(before["pinned_at"], after["pinned_at"]) {
					t.Errorf("save changed pin time: %v -> %v", before["pinned_at"], after["pinned_at"])
				}
				if after["title"] != "$title" || after["content_md"] != "$content" {
					t.Error("update interpreted literal content as MongoDB expressions")
				}
			}
		})
	}
}

func TestCreatingPinnedArticleRecordsPriority(t *testing.T) {
	ctx, coll, repo, _ := pinningStore(t)
	seedPinArticle(t, ctx, coll, "legacy", true, 200, nil)
	a := &model.Article{ID: primitive.NewObjectID(), Title: "new", Slug: "new", Status: "published", IsTop: true}
	if err := repo.Create(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, ok := readPinDocument(t, ctx, coll, a.ID)["pinned_at"].(primitive.DateTime); !ok {
		t.Error("new pinned article has no pin timestamp")
	}
	assertPinOrder(t, ctx, repo, "new", "legacy")
}

func TestMovingPinnedArticleToFrontIsExplicit(t *testing.T) {
	ctx, coll, repo, svc := pinningStore(t)
	a := seedPinArticle(t, ctx, coll, "a", true, 300, nil)
	b := seedPinArticle(t, ctx, coll, "b", true, 200, nil)
	c := seedPinArticle(t, ctx, coll, "c", true, 100, bson.M{"pinned_at": time.Unix(800, 0)})
	assertPinOrder(t, ctx, repo, "c", "a", "b")
	yes, no := true, false
	// An old client repeating is_top=true must not reorder a legacy pin.
	if err := svc.UpdateStatus(ctx, b, "published", &yes, false); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "c", "a", "b")
	if err := svc.UpdateStatus(ctx, b, "published", &yes, true); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "b", "c", "a")
	before := readPinDocument(t, ctx, coll, b)["pinned_at"]
	// Omitted pin flags and repeated flags preserve an existing timestamp.
	for _, flag := range []*bool{nil, &yes} {
		if err := svc.UpdateStatus(ctx, b, "published", flag, false); err != nil {
			t.Fatal(err)
		}
		if after := readPinDocument(t, ctx, coll, b)["pinned_at"]; after != before {
			t.Errorf("publication changed priority: %v -> %v", before, after)
		}
	}
	// A contradictory request must be rejected without unpinning or publishing.
	for _, flag := range []*bool{nil, &no} {
		if err := svc.UpdateStatus(ctx, b, "draft", flag, true); err == nil {
			t.Error("invalid move_to_top request accepted")
		}
	}
	assertPinOrder(t, ctx, repo, "b", "c", "a")
	// Explicit cancellation restores ordinary creation order and removes priority.
	if err := svc.UpdateStatus(ctx, b, "published", &no, false); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "c", "a", "b")
	if err := repo.Update(ctx, a, bson.M{"is_top": false}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, c, bson.M{"is_top": false}); err != nil {
		t.Fatal(err)
	}
	assertPinOrder(t, ctx, repo, "a", "b", "c")
}

func TestCreateArticlePinDefaultsAndExplicitBooleans(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		pinned     bool
	}{
		{"omitted", `{"title":"new","slug":"new","content":"body","status":"published"}`, false},
		{"false", `{"title":"new","slug":"new","content":"body","status":"published","is_top":false}`, false},
		{"true", `{"title":"new","slug":"new","content":"body","status":"published","is_top":true}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, coll, _, svc := pinningStore(t)
			var req model.CreateArticleRequest
			if err := json.Unmarshal([]byte(tc.body), &req); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Create(ctx, &req); err != nil {
				t.Fatal(err)
			}
			var doc bson.M
			if err := coll.FindOne(ctx, bson.M{"slug": "new"}).Decode(&doc); err != nil {
				t.Fatal(err)
			}
			if doc["is_top"] != tc.pinned {
				t.Errorf("is_top=%v, want %v", doc["is_top"], tc.pinned)
			}
			_, hasTime := doc["pinned_at"]
			if hasTime != tc.pinned {
				t.Errorf("timestamp exists=%v, want %v", hasTime, tc.pinned)
			}
		})
	}
}
