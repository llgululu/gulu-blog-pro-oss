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

type PipelineRepository struct {
	coll *mongo.Collection
}

func NewPipelineRepository(db *mongo.Database) *PipelineRepository {
	return &PipelineRepository{coll: db.Collection(model.PipelineCollection)}
}

func (r *PipelineRepository) Create(ctx context.Context, p *model.Pipeline) error {
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	_, err := r.coll.InsertOne(ctx, p)
	return err
}

func (r *PipelineRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Pipeline, error) {
	var p model.Pipeline
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PipelineRepository) FindAll(ctx context.Context, page, pageSize int64) ([]model.Pipeline, int64, error) {
	total, err := r.coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize).
		SetSort(bson.D{
			{Key: "sort_order", Value: 1},
			{Key: "created_at", Value: -1},
		})

	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	list := make([]model.Pipeline, 0)
	if err := cursor.All(ctx, &list); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *PipelineRepository) FindByTrigger(ctx context.Context, trigger string) ([]model.Pipeline, error) {
	opts := options.Find().SetSort(bson.D{
		{Key: "sort_order", Value: 1},
		{Key: "created_at", Value: -1},
	})
	cursor, err := r.coll.Find(ctx, bson.M{"trigger": trigger, "enabled": true}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	list := make([]model.Pipeline, 0)
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PipelineRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func (r *PipelineRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
