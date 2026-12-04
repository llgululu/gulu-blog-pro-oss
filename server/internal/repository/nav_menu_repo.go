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

type NavMenuRepository struct {
	coll *mongo.Collection
}

func NewNavMenuRepository(db *mongo.Database) *NavMenuRepository {
	return &NavMenuRepository{coll: db.Collection(model.NavMenuCollection)}
}

func (r *NavMenuRepository) FindAll(ctx context.Context) ([]model.NavMenu, error) {
	opts := options.Find().SetSort(bson.D{{Key: "sort_order", Value: 1}})
	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]model.NavMenu, 0)
	return items, cursor.All(ctx, &items)
}

func (r *NavMenuRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.NavMenu, error) {
	var item model.NavMenu
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&item)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *NavMenuRepository) Create(ctx context.Context, item *model.NavMenu) error {
	now := time.Now()
	item.CreatedAt = now
	item.UpdatedAt = now
	_, err := r.coll.InsertOne(ctx, item)
	return err
}

func (r *NavMenuRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func (r *NavMenuRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *NavMenuRepository) DeleteByParentID(ctx context.Context, parentID primitive.ObjectID) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"parent_id": parentID})
	return err
}

func (r *NavMenuRepository) BatchUpdateOrder(ctx context.Context, items []model.NavMenu) error {
	for _, item := range items {
		update := bson.M{
			"sort_order": item.SortOrder,
			"parent_id":  item.ParentID,
			"updated_at": time.Now(),
		}
		if _, err := r.coll.UpdateByID(ctx, item.ID, bson.M{"$set": update}); err != nil {
			return err
		}
	}
	return nil
}

func (r *NavMenuRepository) CountByParentID(ctx context.Context, parentID primitive.ObjectID) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{"parent_id": parentID})
}
