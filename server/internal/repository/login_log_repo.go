package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type LoginLogRepository struct {
	coll *mongo.Collection
}

func NewLoginLogRepository(db *mongo.Database) *LoginLogRepository {
	return &LoginLogRepository{coll: db.Collection(model.LoginLogCollection)}
}

func (r *LoginLogRepository) Insert(ctx context.Context, log *model.LoginLog) error {
	// Keep string IDs compatible with existing records, including the legacy empty ID.
	if log.ID == "" {
		log.ID = primitive.NewObjectID().Hex()
	}
	_, err := r.coll.InsertOne(ctx, log)
	return err
}

func (r *LoginLogRepository) FindPaged(ctx context.Context, page, pageSize int64) ([]model.LoginLog, int64, error) {
	total, err := r.coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	logs := make([]model.LoginLog, 0)
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// DeleteAll clears log records without dropping the collection or its indexes.
func (r *LoginLogRepository) DeleteAll(ctx context.Context) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{})
	return err
}
