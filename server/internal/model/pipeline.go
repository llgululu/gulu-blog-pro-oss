package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const PipelineCollection = "pipelines"

type Pipeline struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Description string             `bson:"description" json:"description"`
	Trigger     string             `bson:"trigger" json:"trigger"`
	Code        string             `bson:"code" json:"code"`
	Enabled     bool               `bson:"enabled" json:"enabled"`
	Timeout     int                `bson:"timeout" json:"timeout"`
	SortOrder   int                `bson:"sort_order" json:"sort_order"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

type CreatePipelineRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Trigger     string `json:"trigger" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Enabled     *bool  `json:"enabled"`
	Timeout     *int   `json:"timeout"`
	SortOrder   *int   `json:"sort_order"`
}

type UpdatePipelineRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Trigger     *string `json:"trigger"`
	Code        *string `json:"code"`
	Enabled     *bool   `json:"enabled"`
	Timeout     *int    `json:"timeout"`
	SortOrder   *int    `json:"sort_order"`
}

type TestRunRequest struct {
	Code     string                 `json:"code" binding:"required"`
	Trigger  string                 `json:"trigger"`
	TestData map[string]interface{} `json:"test_data"`
	MockData map[string]interface{} `json:"mock_data"`
	Timeout  int                    `json:"timeout"`
}

type ManualTriggerRequest struct {
	Params map[string]interface{} `json:"params"`
}
