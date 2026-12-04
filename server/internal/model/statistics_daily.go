package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const StatisticsDailyCollection = "statistics_daily"

type StatisticsDaily struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Date            string             `bson:"date" json:"date"` // "YYYY-MM-DD"
	PV              int64              `bson:"pv" json:"pv"`
	UV              int64              `bson:"uv" json:"uv"`
	AvgResponseTime int64              `bson:"avg_response_time" json:"avg_response_time"`
	Source          TrafficSource      `bson:"source" json:"source"`
	TopArticles     []TopArticle       `bson:"top_articles" json:"top_articles"`
}

type TrafficSource struct {
	SearchEngine int64 `bson:"search_engine" json:"search_engine"`
	Direct       int64 `bson:"direct" json:"direct"`
	External     int64 `bson:"external" json:"external"`
	Internal     int64 `bson:"internal" json:"internal"` // SPA 站内路由跳转
}

type TopArticle struct {
	ArticleID primitive.ObjectID `bson:"article_id" json:"article_id"`
	Title     string             `bson:"title" json:"title"`
	Views     int64              `bson:"views" json:"views"`
}
