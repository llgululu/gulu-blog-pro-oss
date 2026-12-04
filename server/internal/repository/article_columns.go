package repository

import (
	"context"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// LoadColumnArticles never returns bodies, password hashes or visitor fingerprints.
func (r *ArticleRepository) LoadColumnArticles(ctx context.Context, ids []primitive.ObjectID, publicOnly bool) ([]model.ColumnArticleRecord, error) {
	result := make([]model.ColumnArticleRecord, 0)
	if len(ids) == 0 {
		return result, nil
	}
	filter := bson.M{}
	if publicOnly {
		filter = publishedFilter()
	}
	filter["_id"] = bson.M{"$in": ids}
	projection := bson.M{"_id": 1, "title": 1, "slug": 1, "cover": 1, "status": 1, "hidden": 1, "deleted_at": 1, "is_encrypted": 1}
	// Derive only the lock flag for legacy records without returning the hash.
	projection["is_encrypted"] = bson.M{"$or": bson.A{
		"$is_encrypted",
		bson.M{"$ne": bson.A{bson.M{"$ifNull": bson.A{"$password", ""}}, ""}},
	}}
	cursor, err := r.coll.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$project", Value: projection}},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	err = cursor.All(ctx, &result)
	return result, err
}
