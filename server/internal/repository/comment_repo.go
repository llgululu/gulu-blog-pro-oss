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

type CommentRepository struct {
	coll *mongo.Collection
}

func NewCommentRepository(db *mongo.Database) *CommentRepository {
	return &CommentRepository{coll: db.Collection(model.CommentCollection)}
}

// FindByArticle returns approved comments for an article, organized as top-level + replies.
func (r *CommentRepository) FindByArticle(ctx context.Context, articleID primitive.ObjectID) ([]model.Comment, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})
	cursor, err := r.coll.Find(ctx, bson.M{
		"article_id": articleID,
		"status":     "approved",
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	comments := make([]model.Comment, 0)
	if err := cursor.All(ctx, &comments); err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *CommentRepository) FindAll(ctx context.Context, page, pageSize int64, status string) ([]model.Comment, int64, error) {
	filter := bson.M{}
	if status != "" && status != "all" {
		filter["status"] = status
	}

	total, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().SetSkip((page - 1) * pageSize).SetLimit(pageSize).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	comments := make([]model.Comment, 0)
	return comments, total, cursor.All(ctx, &comments)
}

func (r *CommentRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Comment, error) {
	var c model.Comment
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CommentRepository) Create(ctx context.Context, comment *model.Comment) error {
	if comment.ID.IsZero() {
		comment.ID = primitive.NewObjectID()
	}
	comment.CreatedAt = time.Now()
	if comment.Status == "" {
		comment.Status = "pending"
	}
	_, err := r.coll.InsertOne(ctx, comment)
	return err
}

func (r *CommentRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": bson.M{"status": status}})
	return err
}

func (r *CommentRepository) SetAdminReply(ctx context.Context, id primitive.ObjectID, reply string) error {
	_, err := r.coll.UpdateByID(ctx, id, bson.M{"$set": bson.M{"admin_reply": reply}})
	return err
}

func (r *CommentRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
