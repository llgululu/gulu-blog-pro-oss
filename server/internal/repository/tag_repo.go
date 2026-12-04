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

type TagRepository struct {
	coll *mongo.Collection
}

func NewTagRepository(db *mongo.Database) *TagRepository {
	return &TagRepository{coll: db.Collection(model.TagCollection)}
}

func (r *TagRepository) FindAll(ctx context.Context) ([]model.Tag, error) {
	opts := options.Find().SetSort(bson.D{{Key: "article_count", Value: -1}})
	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	tags := make([]model.Tag, 0)
	return tags, cursor.All(ctx, &tags)
}

// FindPaged returns tags with pagination and an optional keyword filter
// (matched literally against name and slug), sorted by article_count descending.
func (r *TagRepository) FindPaged(ctx context.Context, page, pageSize int64, keyword string) ([]model.Tag, int64, error) {
	filter := bson.M{}
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		keyword = regexp.QuoteMeta(keyword)
		filter["$or"] = bson.A{
			bson.M{"name": primitive.Regex{Pattern: keyword, Options: "i"}},
			bson.M{"slug": primitive.Regex{Pattern: keyword, Options: "i"}},
		}
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSkip((page - 1) * pageSize).SetLimit(pageSize).
		SetSort(bson.D{{Key: "article_count", Value: -1}, {Key: "_id", Value: 1}})
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	tags := make([]model.Tag, 0)
	return tags, total, cursor.All(ctx, &tags)
}

func (r *TagRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Tag, error) {
	var t model.Tag
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TagRepository) Create(ctx context.Context, tag *model.Tag) error {
	tag.ArticleCount = 0
	tag.CreatedAt = time.Now()
	tag.UpdatedAt = time.Now()
	_, err := r.coll.InsertOne(ctx, tag)
	return err
}

func (r *TagRepository) Update(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": update})
	return err
}

func (r *TagRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *TagRepository) UpdateArticleCount(ctx context.Context, id primitive.ObjectID, count int64) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": bson.M{"article_count": count, "updated_at": time.Now()}})
	return err
}

func (r *TagRepository) SlugExists(ctx context.Context, slug string, excludeID primitive.ObjectID) (bool, error) {
	filter := bson.M{"slug": slug}
	if !excludeID.IsZero() {
		filter["_id"] = bson.M{"$ne": excludeID}
	}
	count, err := r.coll.CountDocuments(ctx, filter)
	return count > 0, err
}
