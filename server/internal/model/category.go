package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

const CategoryCollection = "categories"

type Category struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Slug         string             `bson:"slug" json:"slug"`
	Description  string             `bson:"description" json:"description"`
	ArticleCount int64              `bson:"article_count" json:"article_count"`
	SortOrder    int                `bson:"sort_order" json:"sort_order"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

type CreateCategoryRequest struct {
	Name        string  `json:"name" binding:"required"`
	Slug        *string `json:"slug,omitempty"`
	Description string  `json:"description"`
	SortOrder   int     `json:"sort_order"`
}
