package repository

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"time"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrColumnRevisionConflict = errors.New("column directory changed")
var ErrColumnTooLarge = errors.New("column exceeds BSON document size limit")

type ColumnRepository struct{ coll *mongo.Collection }

func NewColumnRepository(db *mongo.Database) *ColumnRepository {
	return &ColumnRepository{coll: db.Collection(model.ColumnCollection)}
}

func columnFits(c *model.Column) error {
	data, err := bson.Marshal(c)
	if err != nil {
		return err
	}
	if len(data) > 16*1024*1024 {
		return ErrColumnTooLarge
	}
	return nil
}

func (r *ColumnRepository) Create(ctx context.Context, c *model.Column) error {
	if c.ID.IsZero() {
		c.ID = primitive.NewObjectID()
	}
	if c.ArticleIDs == nil {
		c.ArticleIDs = []primitive.ObjectID{}
	}
	if c.Revision == 0 {
		c.Revision = 1
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	c.UpdatedAt = c.CreatedAt
	if c.IsTop && c.PinnedAt == nil {
		pinnedAt := c.CreatedAt
		c.PinnedAt = &pinnedAt
	}
	if err := columnFits(c); err != nil {
		return err
	}
	_, err := r.coll.InsertOne(ctx, c)
	return err
}

func (r *ColumnRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Column, error) {
	var c model.Column
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
	return &c, err
}
func (r *ColumnRepository) FindBySlug(ctx context.Context, slug string) (*model.Column, error) {
	var c model.Column
	err := r.coll.FindOne(ctx, bson.M{"slug": slug}).Decode(&c)
	return &c, err
}
func columnSort() bson.D {
	return bson.D{{Key: "is_top", Value: -1}, {Key: "pinned_at", Value: -1}, {Key: "sort_order", Value: 1}, {Key: "created_at", Value: -1}, {Key: "_id", Value: 1}}
}
// Normalize legacy missing pin flags before sorting so all unpinned columns
// retain their existing sort_order/creation order without a data migration.
func columnListPipeline(filter bson.M) mongo.Pipeline {
	return mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$addFields", Value: bson.M{"is_top": bson.M{"$ifNull": bson.A{"$is_top", false}}}}},
		{{Key: "$addFields", Value: bson.M{"pinned_at": bson.M{"$cond": bson.A{"$is_top", "$pinned_at", "$$REMOVE"}}}}},
		{{Key: "$sort", Value: columnSort()}},
	}
}
func (r *ColumnRepository) List(ctx context.Context, q model.ColumnQuery) ([]model.Column, int64, error) {
	filter := bson.M{}
	if q.Keyword != "" {
		regex := primitive.Regex{Pattern: regexp.QuoteMeta(q.Keyword), Options: "i"}
		filter["$or"] = bson.A{
			bson.M{"name": regex}, bson.M{"slug": regex},
			bson.M{"summary": regex}, bson.M{"description": regex},
		}
	}
	if q.Kind != "" {
		filter["kind"] = q.Kind
	}
	if q.Status != "" {
		filter["status"] = q.Status
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 100 {
		q.PageSize = 10
	}
	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	pipeline := append(columnListPipeline(filter),
		bson.D{{Key: "$skip", Value: (q.Page - 1) * q.PageSize}},
		bson.D{{Key: "$limit", Value: q.PageSize}},
	)
	cursor, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	result := make([]model.Column, 0)
	err = cursor.All(ctx, &result)
	return result, total, err
}
func (r *ColumnRepository) FindByArticle(ctx context.Context, id primitive.ObjectID, publicOnly bool) ([]model.Column, error) {
	filter := bson.M{"article_ids": id}
	if publicOnly {
		filter["status"] = "published"
	}
	cursor, err := r.coll.Aggregate(ctx, columnListPipeline(filter))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	result := make([]model.Column, 0)
	err = cursor.All(ctx, &result)
	return result, err
}
func columnMetadataSet(p model.ColumnMetadataPatch) bson.M {
	set := bson.M{"updated_at": time.Now().UTC()}
	if p.Name != nil {
		set["name"] = *p.Name
	}
	if p.Cover != nil {
		set["cover"] = *p.Cover
	}
	if p.Summary != nil {
		set["summary"] = *p.Summary
	}
	if p.Description != nil {
		set["description"] = *p.Description
	}
	if p.DescriptionFormat != nil {
		set["description_format"] = *p.DescriptionFormat
	}
	if p.Kind != nil {
		set["kind"] = *p.Kind
	}
	if p.Status != nil {
		set["status"] = *p.Status
	}
	if p.Progress != nil {
		set["progress"] = *p.Progress
	}
	if p.IsTop != nil {
		set["is_top"] = *p.IsTop
	}
	if p.SortOrder != nil {
		set["sort_order"] = *p.SortOrder
	}
	return set
}
func (r *ColumnRepository) UpdateMetadata(ctx context.Context, id primitive.ObjectID, p model.ColumnMetadataPatch) (*model.Column, error) {
	var c model.Column
	err := r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id}, pinnedContentUpdate(columnMetadataSet(p), p.MoveToTop), options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&c)
	return &c, err
}

// UpdateWithDirectory writes metadata, publication state and chapter order in one
// document update. A stale directory revision rejects the entire save.
func (r *ColumnRepository) UpdateWithDirectory(ctx context.Context, id primitive.ObjectID, revision int64, p model.ColumnMetadataPatch, ids []primitive.ObjectID) (*model.Column, error) {
	current, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.Revision != revision {
		return nil, ErrColumnRevisionConflict
	}
	if ids == nil {
		ids = []primitive.ObjectID{}
	}
	set := columnMetadataSet(p)
	set["article_ids"] = ids
	set["revision"] = revision
	if !slices.Equal(current.ArticleIDs, ids) {
		set["revision"] = revision + 1
	}
	// Check the combined document, including the metadata being saved.
	encoded, err := bson.Marshal(current)
	if err != nil {
		return nil, err
	}
	var candidate bson.M
	if err := bson.Unmarshal(encoded, &candidate); err != nil {
		return nil, err
	}
	for key, value := range set {
		candidate[key] = value
	}
	if p.IsTop != nil && *p.IsTop {
		candidate["pinned_at"] = time.Now().UTC()
	}
	encoded, err = bson.Marshal(candidate)
	if err != nil {
		return nil, err
	}
	if len(encoded) > 16*1024*1024 {
		return nil, ErrColumnTooLarge
	}
	var saved model.Column
	err = r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id, "revision": revision}, pinnedContentUpdate(set, p.MoveToTop), options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&saved)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrColumnRevisionConflict
	}
	return &saved, err
}
func (r *ColumnRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	result, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err == nil && result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return err
}
func (r *ColumnRepository) ReplaceArticles(ctx context.Context, id primitive.ObjectID, revision int64, ids []primitive.ObjectID) (*model.Column, error) {
	c, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.Revision != revision {
		return nil, ErrColumnRevisionConflict
	}
	if ids == nil {
		ids = []primitive.ObjectID{}
	}
	c.ArticleIDs = ids
	c.Revision++
	c.UpdatedAt = time.Now().UTC()
	if err := columnFits(c); err != nil {
		return nil, err
	}
	var updated model.Column
	err = r.coll.FindOneAndUpdate(ctx, bson.M{"_id": id, "revision": revision}, bson.M{"$set": bson.M{"article_ids": ids, "updated_at": c.UpdatedAt}, "$inc": bson.M{"revision": 1}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrColumnRevisionConflict
	}
	return &updated, err
}
func (r *ColumnRepository) SetMembership(ctx context.Context, id, articleID primitive.ObjectID, include bool) (*model.Column, error) {
	for attempt := 0; attempt < 8; attempt++ {
		c, err := r.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		contains := slices.Contains(c.ArticleIDs, articleID)
		if contains == include {
			return c, nil
		}
		ids := slices.Clone(c.ArticleIDs)
		if include {
			ids = append(ids, articleID)
		} else {
			ids = slices.DeleteFunc(ids, func(v primitive.ObjectID) bool { return v == articleID })
		}
		updated, err := r.ReplaceArticles(ctx, id, c.Revision, ids)
		if errors.Is(err, ErrColumnRevisionConflict) {
			continue
		}
		return updated, err
	}
	return nil, ErrColumnRevisionConflict
}
