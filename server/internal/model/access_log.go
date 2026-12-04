package model

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const AccessLogCollection = "access_logs"

type AccessLog struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	IP             string             `bson:"ip" json:"ip"`
	URL            string             `bson:"url" json:"url"`
	Method         string             `bson:"method" json:"method"`
	UA             string             `bson:"ua" json:"ua"`
	Referer        string             `bson:"referer" json:"referer"`
	SessionID      string             `bson:"session_id" json:"session_id"`
	ResponseTimeMs int64              `bson:"response_time_ms" json:"response_time_ms"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
}
