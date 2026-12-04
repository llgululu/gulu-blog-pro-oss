package repository

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type CategoryRepository struct {
	coll *mongo.Collection
}

func NewCategoryRepository(db *mongo.Database) *CategoryRepository {
	return &CategoryRepository{coll: db.Collection(model.CategoryCollection)}
}

func (r *CategoryRepository) FindAll(ctx context.Context) ([]model.Category, error) {
	opts := options.Find().SetSort(bson.D{{Key: "sort_order", Value: 1}})
	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	categories := make([]model.Category, 0)
	return categories, cursor.All(ctx, &categories)
}

// FindPaged returns categories with pagination and an optional keyword filter
// (matched against name, slug and description), sorted by sort_order ascending.
func (r *CategoryRepository) FindPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Category, int64, error) {
	filter := bson.M{}
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		keyword = regexp.QuoteMeta(keyword)
		filter["$or"] = bson.A{
			bson.M{"name": primitive.Regex{Pattern: keyword, Options: "i"}},
			bson.M{"slug": primitive.Regex{Pattern: keyword, Options: "i"}},
			bson.M{"description": primitive.Regex{Pattern: keyword, Options: "i"}},
		}
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSkip((page - 1) * pageSize).SetLimit(pageSize).
		SetSort(bson.D{{Key: "sort_order", Value: 1}, {Key: "_id", Value: 1}})
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	categories := make([]model.Category, 0)
	return categories, total, cursor.All(ctx, &categories)
}

func (r *CategoryRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Category, error) {
	var c model.Category
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) FindBySlug(ctx context.Context, slug string) (*model.Category, error) {
	var c model.Category
	err := r.coll.FindOne(ctx, bson.M{"slug": slug}).Decode(&c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) Create(ctx context.Context, cat *model.Category) error {
	cat.ArticleCount = 0
	cat.CreatedAt = time.Now()
	cat.UpdatedAt = time.Now()
	_, err := r.coll.InsertOne(ctx, cat)
	return err
}

func (r *CategoryRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func (r *CategoryRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *CategoryRepository) UpdateArticleCount(ctx context.Context, id primitive.ObjectID, count int64) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": bson.M{"article_count": count, "updated_at": time.Now()}})
	return err
}

func (r *CategoryRepository) SlugExists(ctx context.Context, slug string, excludeID primitive.ObjectID) (bool, error) {
	filter := bson.M{"slug": slug}
	if !excludeID.IsZero() {
		filter["_id"] = bson.M{"$ne": excludeID}
	}
	count, err := r.coll.CountDocuments(ctx, filter)
	return count > 0, err
}
