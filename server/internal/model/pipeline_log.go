package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const PipelineLogCollection = "pipeline_logs"

type PipelineLog struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PipelineID   primitive.ObjectID `bson:"pipeline_id" json:"pipeline_id"`
	PipelineName string             `bson:"pipeline_name" json:"pipeline_name"`
	Event        string             `bson:"event" json:"event"`
	Status       string             `bson:"status" json:"status"`
	InputData    string             `bson:"input_data" json:"input_data"`
	OutputData   string             `bson:"output_data" json:"output_data"`
	Error        string             `bson:"error" json:"error"`
	Duration     int64              `bson:"duration" json:"duration"`
	ConsoleLog   string             `bson:"console_log" json:"console_log"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
}
