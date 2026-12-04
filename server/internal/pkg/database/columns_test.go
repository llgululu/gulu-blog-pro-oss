package database

import (
	"reflect"
	"sync"
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestColumnSeedPreservesExistingMenus(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	coll := db.Collection("nav_menus")
	doc := bson.M{"_id": primitive.NewObjectID(), "label": "custom", "url": "/custom", "sort_order": int32(99), "unknown": "keep"}
	if _, err := coll.InsertOne(ctx, doc); err != nil {
		t.Fatal(err)
	}
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	var got bson.M
	if err := coll.FindOne(ctx, bson.M{"_id": doc["_id"]}).Decode(&got); err != nil {
		t.Fatal(err)
	}
	count, _ := coll.CountDocuments(ctx, bson.M{})
	if count != 2 || !reflect.DeepEqual(got, doc) {
		t.Fatalf("expected unchanged custom menu plus column entry: %v", got)
	}
	var added bson.M
	if err := coll.FindOne(ctx, bson.M{"url": "/columns"}).Decode(&added); err != nil {
		t.Fatal(err)
	}
	if added["sort_order"] != int32(100) || added["type"] != "internal" || added["target"] != "_self" || added["parent_id"] != nil {
		t.Fatalf("column entry: %v", added)
	}
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	count, _ = coll.CountDocuments(ctx, bson.M{})
	if count != 2 {
		t.Fatalf("duplicate seeded entry: %d", count)
	}
}
func TestColumnSeedAddsEntryOnceForEmptyMenus(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	count, err := db.Collection("nav_menus").CountDocuments(ctx, bson.M{"url": "/columns"})
	if err != nil || count != 1 {
		t.Fatalf("new default column menu: %d %v", count, err)
	}
}

func TestColumnSeedPreservesCustomizedColumnEntry(t *testing.T) {
	for _, url := range []string{"/columns", "/columns/"} {
		t.Run(url, func(t *testing.T) {
			ctx, db := testutil.Mongo(t)
			coll := db.Collection("nav_menus")
			doc := bson.M{"_id": primitive.NewObjectID(), "label": "专题", "type": "internal", "url": url, "target": "_blank", "sort_order": int32(8), "unknown": "keep"}
			if _, err := coll.InsertOne(ctx, doc); err != nil {
				t.Fatal(err)
			}
			if err := SeedNavMenus(ctx, db); err != nil {
				t.Fatal(err)
			}
			var got bson.M
			if err := coll.FindOne(ctx, bson.M{"_id": doc["_id"]}).Decode(&got); err != nil {
				t.Fatal(err)
			}
			count, err := coll.CountDocuments(ctx, bson.M{})
			if err != nil || count != 1 || !reflect.DeepEqual(got, doc) {
				t.Fatalf("existing entry changed: %v %v", got, err)
			}
		})
	}
}

func TestColumnSeedAppendsAfterRootMenus(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	coll := db.Collection("nav_menus")
	parent := primitive.NewObjectID()
	if _, err := coll.InsertMany(ctx, []interface{}{
		bson.M{"_id": parent, "label": "根菜单", "url": "/custom", "sort_order": int32(10)},
		bson.M{"label": "子菜单", "url": "/child", "parent_id": parent, "sort_order": int32(900)},
	}); err != nil {
		t.Fatal(err)
	}
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	var added bson.M
	if err := coll.FindOne(ctx, bson.M{"url": "/columns"}).Decode(&added); err != nil {
		t.Fatal(err)
	}
	if added["sort_order"] != int32(11) {
		t.Fatalf("must append after roots, not child order: %v", added)
	}
}

func TestColumnSeedInsertsBeforeCategories(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	coll := db.Collection("nav_menus")
	if _, err := coll.InsertMany(ctx, []interface{}{
		bson.M{"label": "首页", "url": "/", "sort_order": int32(1)},
		bson.M{"label": "文章", "url": "/articles", "sort_order": int32(2)},
		bson.M{"label": "分类", "url": "/categories", "sort_order": int32(3)},
		bson.M{"label": "标签", "url": "/tags", "sort_order": int32(4)},
		bson.M{"label": "关于", "url": "/about", "sort_order": int32(5)},
		bson.M{"label": "友链", "url": "/links", "sort_order": int32(6)},
	}); err != nil {
		t.Fatal(err)
	}
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	cursor, err := coll.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "sort_order", Value: 1}}))
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		URL string `bson:"url"`
	}
	if err := cursor.All(ctx, &entries); err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, entry := range entries {
		order = append(order, entry.URL)
	}
	want := []string{"/", "/articles", "/columns", "/categories", "/tags", "/about", "/links"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("column must lead categories: %v", order)
	}
	if err := SeedNavMenus(ctx, db); err != nil {
		t.Fatal(err)
	}
	count, err := coll.CountDocuments(ctx, bson.M{"url": "/columns"})
	if err != nil || count != 1 {
		t.Fatalf("second seed run must be a no-op: %d %v", count, err)
	}
}

func TestColumnSeedConcurrentStartupAddsOneEntry(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	coll := db.Collection("nav_menus")
	if _, err := coll.InsertOne(ctx, bson.M{"label": "custom", "url": "/custom", "sort_order": int32(10)}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := SeedNavMenus(ctx, db); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	count, err := coll.CountDocuments(ctx, bson.M{"url": "/columns"})
	if err != nil || count != 1 {
		t.Fatalf("concurrent startup produced %d entries: %v", count, err)
	}
}
