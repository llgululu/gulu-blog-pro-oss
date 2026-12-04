package model

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const CommentCollection = "comments"

type Comment struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	ArticleID  primitive.ObjectID  `bson:"article_id" json:"article_id"`
	Nickname   string              `bson:"nickname" json:"nickname"`
	Email      string              `bson:"email" json:"email"`
	Content    string              `bson:"content" json:"content"`
	Status     string              `bson:"status" json:"status"` // "pending" | "approved" | "rejected"
	ReplyTo    *primitive.ObjectID `bson:"reply_to" json:"reply_to,omitempty"`
	AdminReply string              `bson:"admin_reply" json:"admin_reply,omitempty"`
	CreatedAt  time.Time           `bson:"created_at" json:"created_at"`
}

type CreateCommentRequest struct {
	Nickname string `json:"nickname" binding:"required"`
	Email    string `json:"email"`
	Content  string `json:"content" binding:"required"`
	ReplyTo  string `json:"reply_to"`
}

// CommentPublicReply is a single reply nested under a top-level comment.
type CommentPublicReply struct {
	ID              string `json:"id"`
	Nickname        string `json:"nickname"`
	Content         string `json:"content"`
	ReplyTo         string `json:"reply_to"`
	ReplyToNickname string `json:"reply_to_nickname,omitempty"`
	IsAdmin         bool   `json:"is_admin,omitempty"`
	CreatedAt       string `json:"created_at"`
}

// CommentPublic is a top-level comment with nested replies, as consumed by
// the frontend CommentItem component.
type CommentPublic struct {
	ID        string               `json:"id"`
	ArticleID string               `json:"article_id"`
	Nickname  string               `json:"nickname"`
	Content   string               `json:"content"`
	ReplyTo   string               `json:"reply_to"`
	Replies   []CommentPublicReply `json:"replies"`
	CreatedAt string               `json:"created_at"`
}
