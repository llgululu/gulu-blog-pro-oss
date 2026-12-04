package database

import (
	"context"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateColumnIndexes(ctx context.Context, db *mongo.Database) error {
	_, err := db.Collection(model.ColumnCollection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "slug", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "sort_order", Value: 1}, {Key: "_id", Value: 1}}},
		{Keys: bson.D{{Key: "article_ids", Value: 1}}},
	})
	return err
}
