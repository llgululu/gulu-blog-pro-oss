package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

const TagCollection = "tags"

type Tag struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Slug         string             `bson:"slug" json:"slug"`
	ArticleCount int64              `bson:"article_count" json:"article_count"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

type CreateTagRequest struct {
	Name string  `json:"name" binding:"required"`
	Slug *string `json:"slug,omitempty"`
}
