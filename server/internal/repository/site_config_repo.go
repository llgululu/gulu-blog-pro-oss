package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type SiteConfigRepository struct {
	coll *mongo.Collection
}

func NewSiteConfigRepository(db *mongo.Database) *SiteConfigRepository {
	return &SiteConfigRepository{coll: db.Collection(model.SiteConfigCollection)}
}

func (r *SiteConfigRepository) FindAll(ctx context.Context) ([]model.SiteConfig, error) {
	cursor, err := r.coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	configs := make([]model.SiteConfig, 0)
	if err := cursor.All(ctx, &configs); err != nil {
		return nil, err
	}
	return configs, nil
}

// FindByKeys ensures public callers never load unrelated private configuration.
func (r *SiteConfigRepository) FindByKeys(ctx context.Context, keys []string) ([]model.SiteConfig, error) {
	configs := make([]model.SiteConfig, 0)
	if len(keys) == 0 {
		return configs, nil
	}
	cursor, err := r.coll.Find(ctx, bson.M{"key": bson.M{"$in": keys}}, options.Find().SetProjection(bson.M{"_id": 0, "key": 1, "value": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &configs); err != nil {
		return nil, err
	}
	return configs, nil
}

func (r *SiteConfigRepository) FindByKey(ctx context.Context, key string) (*model.SiteConfig, error) {
	var c model.SiteConfig
	err := r.coll.FindOne(ctx, bson.M{"key": key}).Decode(&c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *SiteConfigRepository) Upsert(ctx context.Context, key, value string) error {
	opts := options.Update().SetUpsert(true)
	_, err := r.coll.UpdateOne(ctx, bson.M{"key": key}, bson.M{
		"$set": bson.M{"value": value},
	}, opts)
	return err
}
