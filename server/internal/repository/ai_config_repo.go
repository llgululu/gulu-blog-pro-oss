package repository

import (
	"context"
	"errors"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrAIRevision = errors.New("AI configuration revision conflict")

type AIConfigRepository struct{ coll *mongo.Collection }

func NewAIConfigRepository(db *mongo.Database) *AIConfigRepository {
	return &AIConfigRepository{db.Collection(model.AIConfigCollection)}
}
func (r *AIConfigRepository) Load(ctx context.Context) (model.AIConfig, error) {
	var v model.AIConfig
	err := r.coll.FindOne(ctx, bson.M{"_id": "singleton"}).Decode(&v)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return model.AIConfig{}, nil
	}
	if err != nil {
		return model.AIConfig{}, errors.New("AI 配置读取失败")
	}
	return v, nil
}
func (r *AIConfigRepository) Replace(ctx context.Context, rev int64, v model.AIConfig) (model.AIConfig, error) {
	v.Revision = rev + 1
	raw, encodeErr := bson.Marshal(v)
	if encodeErr != nil {
		return model.AIConfig{}, errors.New("AI 配置编码失败")
	}
	doc := bson.M{}
	if bson.Unmarshal(raw, &doc) != nil {
		return model.AIConfig{}, errors.New("AI 配置编码失败")
	}
	doc["_id"] = "singleton"
	if rev == 0 {
		_, e := r.coll.InsertOne(ctx, doc)
		if mongo.IsDuplicateKeyError(e) {
			return v, ErrAIRevision
		}
		if e != nil {
			return model.AIConfig{}, errors.New("AI 配置保存失败")
		}
		return v, nil
	}
	result, e := r.coll.ReplaceOne(ctx, bson.M{"_id": "singleton", "revision": rev}, doc)
	if e != nil {
		return model.AIConfig{}, errors.New("AI 配置保存失败")
	}
	if result.MatchedCount != 1 {
		return v, ErrAIRevision
	}
	return v, nil
}
