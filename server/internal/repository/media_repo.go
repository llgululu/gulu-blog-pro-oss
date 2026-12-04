package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type MediaRepository struct {
	coll *mongo.Collection
}

func NewMediaRepository(db *mongo.Database) *MediaRepository {
	return &MediaRepository{coll: db.Collection(model.MediaCollection)}
}

func (r *MediaRepository) FindPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Media, int64, error) {
	filter := bson.M{}
	if keyword != "" {
		filter["original_name"] = primitive.Regex{Pattern: keyword, Options: "i"}
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSkip((page - 1) * pageSize).SetLimit(pageSize).
		SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	media := make([]model.Media, 0)
	return media, total, cursor.All(ctx, &media)
}

func (r *MediaRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Media, error) {
	var m model.Media
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MediaRepository) Create(ctx context.Context, media *model.Media) error {
	_, err := r.coll.InsertOne(ctx, media)
	return err
}

func (r *MediaRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
