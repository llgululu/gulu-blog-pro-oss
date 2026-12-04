package repository

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// pinnedContentUpdate changes pin state and priority atomically. Repeating an old
// is_top=true request preserves priority unless moveToTop was explicitly set.
func pinnedContentUpdate(update bson.M, moveToTop bool) interface{} {
	now := time.Now()
	update["updated_at"] = now
	isTop, changesPin := update["is_top"].(bool)
	if !changesPin {
		return bson.M{"$set": update}
	}

	set := bson.M{}
	for key, value := range update {
		// Pipeline values are expressions: content text beginning with "$" must
		// remain literal, including nested arrays/objects.
		set[key] = bson.M{"$literal": value}
	}
	set["pinned_at"] = "$$REMOVE"
	if isTop {
		set["pinned_at"] = bson.M{"$cond": bson.A{
			bson.M{"$or": bson.A{moveToTop, bson.M{"$ne": bson.A{
				bson.M{"$ifNull": bson.A{"$is_top", false}}, true,
			}}}},
			now,
			bson.M{"$ifNull": bson.A{"$pinned_at", "$$REMOVE"}},
		}}
	}
	return mongo.Pipeline{{{Key: "$set", Value: set}}}
}

