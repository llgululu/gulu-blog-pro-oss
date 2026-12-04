package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type DonationRepository struct {
	coll *mongo.Collection
}

func NewDonationRepository(db *mongo.Database) *DonationRepository {
	return &DonationRepository{coll: db.Collection(model.DonationCollection)}
}

// UpsertByName 同名捐赠者覆盖旧记录（与 VanBlog 行为一致）。
func (r *DonationRepository) UpsertByName(ctx context.Context, d *model.Donation) error {
	filter := bson.M{"name": d.Name}
	update := bson.M{"$set": d}
	_, err := r.coll.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
	return err
}

// List 按金额降序、时间降序排列（鸣谢榜）。
func (r *DonationRepository) List(ctx context.Context) ([]model.Donation, error) {
	cursor, err := r.coll.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{
		{Key: "amount", Value: -1},
		{Key: "created_at", Value: -1},
	}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var list []model.Donation
	return list, cursor.All(ctx, &list)
}

func (r *DonationRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
