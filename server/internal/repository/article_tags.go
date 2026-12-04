package repository

import (
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Article tags are stored as names. Older editor versions wrote IDs instead.
func articleTagFilter(values []string) bson.M {
	ids := make([]primitive.ObjectID, 0)
	for _, value := range values {
		if id, err := primitive.ObjectIDFromHex(value); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return bson.M{"name": bson.M{"$in": values}}
	}
	return bson.M{"$or": bson.A{
		bson.M{"name": bson.M{"$in": values}},
		bson.M{"_id": bson.M{"$in": ids}},
	}}
}

func articleTagRefs(values []string, tags []model.Tag) []model.RefItem {
	lookup := make(map[string]model.Tag, len(tags)*2)
	for _, tag := range tags {
		lookup[tag.ID.Hex()] = tag
	}
	// Names take precedence because they are the canonical storage format.
	for _, tag := range tags {
		lookup[tag.Name] = tag
	}
	refs := make([]model.RefItem, 0, len(values))
	seen := make(map[primitive.ObjectID]bool)
	for _, value := range values {
		if tag, ok := lookup[value]; ok && !seen[tag.ID] {
			refs = append(refs, model.RefItem{ID: tag.ID.Hex(), Name: tag.Name})
			seen[tag.ID] = true
		}
	}
	return refs
}
