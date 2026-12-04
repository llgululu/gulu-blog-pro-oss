package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const MediaCollection = "media"

type Media struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	URL          string             `bson:"url" json:"url"`
	FileName     string             `bson:"file_name" json:"file_name"`
	OriginalName string             `bson:"original_name" json:"original_name"`
	Size         int64              `bson:"size" json:"size"`
	Format       string             `bson:"format" json:"format"`
	Width        int                `bson:"width" json:"width"`
	Height       int                `bson:"height" json:"height"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
}
