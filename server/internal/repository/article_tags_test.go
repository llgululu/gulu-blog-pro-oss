package repository

import (
	"reflect"
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestArticleTagFilterSupportsNamesAndLegacyIDs(t *testing.T) {
	id := primitive.NewObjectID()
	values := []string{"Go", id.Hex()}
	want := bson.M{"$or": bson.A{
		bson.M{"name": bson.M{"$in": values}},
		bson.M{"_id": bson.M{"$in": []primitive.ObjectID{id}}},
	}}
	if got := articleTagFilter(values); !reflect.DeepEqual(got, want) {
		t.Fatalf("tag filter = %#v, want %#v", got, want)
	}
}

func TestArticleTagRefsPreserveOrderAndDeduplicateMixedReferences(t *testing.T) {
	goTag := model.Tag{ID: primitive.NewObjectID(), Name: "Go"}
	vueTag := model.Tag{ID: primitive.NewObjectID(), Name: "Vue"}
	want := []model.RefItem{{ID: vueTag.ID.Hex(), Name: "Vue"}, {ID: goTag.ID.Hex(), Name: "Go"}}
	got := articleTagRefs([]string{vueTag.ID.Hex(), "Go", goTag.ID.Hex(), "missing"}, []model.Tag{goTag, vueTag})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tag refs = %#v, want %#v", got, want)
	}
}
