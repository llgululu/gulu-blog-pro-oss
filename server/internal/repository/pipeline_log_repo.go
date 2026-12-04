package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type PipelineLogRepository struct {
	coll *mongo.Collection
}

func NewPipelineLogRepository(db *mongo.Database) *PipelineLogRepository {
	return &PipelineLogRepository{coll: db.Collection(model.PipelineLogCollection)}
}

func (r *PipelineLogRepository) Create(ctx context.Context, log *model.PipelineLog) error {
	log.CreatedAt = time.Now()
	_, err := r.coll.InsertOne(ctx, log)
	return err
}

func (r *PipelineLogRepository) FindByPipelineID(ctx context.Context, pipelineID primitive.ObjectID, page, pageSize int64) ([]model.PipelineLog, int64, error) {
	filter := bson.M{"pipeline_id": pipelineID}
	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	list := make([]model.PipelineLog, 0)
	if err := cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *PipelineLogRepository) FindAll(ctx context.Context, page, pageSize int64, pipelineID *primitive.ObjectID, status string) ([]model.PipelineLog, int64, error) {
	filter := bson.M{}
	if pipelineID != nil {
		filter["pipeline_id"] = *pipelineID
	}
	if status != "" {
		filter["status"] = status
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	list := make([]model.PipelineLog, 0)
	if err := cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *PipelineLogRepository) DeleteByPipelineID(ctx context.Context, pipelineID primitive.ObjectID) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"pipeline_id": pipelineID})
	return err
}

// DeleteAll clears log records without dropping the collection or its indexes.
func (r *PipelineLogRepository) DeleteAll(ctx context.Context) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{})
	return err
}
