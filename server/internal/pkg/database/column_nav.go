package database

import (
	"context"
	"fmt"
	"math"
	"time"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// A stable ID prevents simultaneous startup backfills from creating duplicates.
// Existing user-created entries keep their own IDs and all their settings.
var columnNavMenuID = primitive.ObjectID{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xc0, 1}

func ensureColumnNavMenu(ctx context.Context, db *mongo.Database) error {
	coll := db.Collection(model.NavMenuCollection)
	filter := bson.M{"url": bson.M{"$in": []string{"/columns", "/columns/"}}}
	count, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to check column navigation: %w", err)
	}
	if count > 0 {
		return nil
	}

	// The default order puts 专栏 right before 分类; only fall back to appending
	// at the end when no categories entry exists to anchor the position.
	var last model.NavMenu
	err = coll.FindOne(ctx, bson.M{"parent_id": nil}, options.FindOne().SetSort(bson.D{{Key: "sort_order", Value: -1}})).Decode(&last)
	if err != nil && err != mongo.ErrNoDocuments {
		return fmt.Errorf("failed to read navigation order: %w", err)
	}
	if last.SortOrder == math.MaxInt {
		return fmt.Errorf("cannot insert column navigation: sort order is at capacity")
	}
	sortOrder := last.SortOrder + 1
	var categories model.NavMenu
	err = coll.FindOne(ctx,
		bson.M{"url": bson.M{"$in": []string{"/categories", "/categories/"}}, "parent_id": nil},
		options.FindOne().SetSort(bson.D{{Key: "sort_order", Value: 1}}),
	).Decode(&categories)
	switch {
	case err == nil:
		if _, err := coll.UpdateMany(ctx,
			bson.M{"parent_id": nil, "sort_order": bson.M{"$gte": categories.SortOrder}},
			bson.M{"$inc": bson.M{"sort_order": 1}},
		); err != nil {
			return fmt.Errorf("failed to shift navigation order: %w", err)
		}
		sortOrder = categories.SortOrder
	case err == mongo.ErrNoDocuments:
	default:
		return fmt.Errorf("failed to read categories navigation: %w", err)
	}
	now := time.Now()
	entry := model.NavMenu{ID: columnNavMenuID, Label: "专栏", Type: "internal", URL: "/columns", Target: "_self", SortOrder: sortOrder, CreatedAt: now, UpdatedAt: now}
	_, err = coll.UpdateOne(ctx, filter, bson.M{"$setOnInsert": entry}, options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		// Another process may have inserted the reserved ID after our first read.
		// Concurrent shifts can only leave harmless gaps, never reorder entries.
		if n, checkErr := coll.CountDocuments(ctx, filter); checkErr == nil && n > 0 {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("failed to add column navigation: %w", err)
	}
	return nil
}
