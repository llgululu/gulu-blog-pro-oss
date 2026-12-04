package stats

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

// 前台文章详情路由：/article/<slug>
var frontArticlePathPattern = regexp.MustCompile(`^/article/([^/]+)/?$`)

// AggregateDaily aggregates pageviews (and API response time) for the given
// date (YYYY-MM-DD) and writes the result into statistics_daily.
func AggregateDaily(ctx context.Context, db *mongo.Database, date string) error {
	coll := db.Collection(model.StatisticsDailyCollection)
	pvColl := db.Collection(model.PageviewCollection)
	logColl := db.Collection(model.AccessLogCollection)

	// Parse the date boundaries.
	dayStart, err := time.Parse("2006-01-02", date)
	if err != nil {
		return err
	}
	dayEnd := dayStart.AddDate(0, 0, 1)

	pvFilter := bson.M{
		"created_at": bson.M{
			"$gte": dayStart,
			"$lt":  dayEnd,
		},
	}

	// PV：真实页面浏览次数（前端埋点），不再是 API 请求总数。
	pv, err := pvColl.CountDocuments(ctx, pvFilter)
	if err != nil {
		return err
	}

	// UV：按匿名访客 ID 去重（NAT 多设备、动态 IP 不再互相污染）。
	uvResults, err := pvColl.Distinct(ctx, "visitor_id", pvFilter)
	if err != nil {
		return err
	}
	uv := int64(len(uvResults))

	// 平均响应时间仍来自 API 访问日志（它的语义本来就是接口性能）。
	avgPipeline := []bson.M{
		{"$match": bson.M{
			"created_at": bson.M{
				"$gte": dayStart,
				"$lt":  dayEnd,
			},
		}},
		{"$group": bson.M{"_id": nil, "avg": bson.M{"$avg": "$response_time_ms"}}},
	}
	avgCursor, err := logColl.Aggregate(ctx, avgPipeline)
	if err != nil {
		return err
	}
	defer avgCursor.Close(ctx)
	var avgResult []struct {
		Avg float64 `bson:"avg"`
	}
	avgCursor.All(ctx, &avgResult)
	var avgResponseTime int64
	if len(avgResult) > 0 {
		avgResponseTime = int64(avgResult[0].Avg)
	}

	// 流量来源：按 (internal, referer) 分组后科学分类。
	refPipeline := []bson.M{
		{"$match": pvFilter},
		{"$group": bson.M{
			"_id":      bson.M{"internal": "$internal", "referer": "$referer"},
			"count":    bson.M{"$sum": 1},
		}},
	}
	refCursor, err := pvColl.Aggregate(ctx, refPipeline)
	if err != nil {
		return err
	}
	defer refCursor.Close(ctx)
	var refResults []struct {
		ID struct {
			Internal bool   `bson:"internal"`
			Referer  string `bson:"referer"`
		} `bson:"_id"`
		Count int64 `bson:"count"`
	}
	refCursor.All(ctx, &refResults)

	var source model.TrafficSource
	for _, r := range refResults {
		switch ClassifyReferer(r.ID.Referer, r.ID.Internal) {
		case SourceSearch:
			source.SearchEngine += r.Count
		case SourceDirect:
			source.Direct += r.Count
		case SourceInternal:
			source.Internal += r.Count
		default:
			source.External += r.Count
		}
	}

	// 热门文章：按前台文章页浏览量统计。
	topPipeline := []bson.M{
		{"$match": pvFilter},
		{"$match": bson.M{"path": bson.M{"$regex": "^/article/"}}},
		{"$group": bson.M{"_id": "$path", "count": bson.M{"$sum": 1}}},
		{"$sort": bson.M{"count": -1}},
		{"$limit": 10},
	}
	topCursor, err := pvColl.Aggregate(ctx, topPipeline)
	if err != nil {
		return err
	}
	defer topCursor.Close(ctx)
	var topResults []struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	topCursor.All(ctx, &topResults)

	topArticles := make([]model.TopArticle, 0, len(topResults))
	articleColl := db.Collection(model.ArticleCollection)
	for _, t := range topResults {
		match := frontArticlePathPattern.FindStringSubmatch(t.ID)
		if match == nil {
			continue
		}
		slug := match[1]
		var a model.Article
		err := articleColl.FindOne(ctx, bson.M{"slug": slug}).Decode(&a)
		if err == nil {
			topArticles = append(topArticles, model.TopArticle{
				ArticleID: a.ID,
				Title:     a.Title,
				Views:     t.Count,
			})
		}
	}

	// Upsert into statistics_daily. The _id is omitted from $set so MongoDB
	// generates one on insert and never tries to mutate it on update.
	doc := model.StatisticsDaily{
		Date:            date,
		PV:              pv,
		UV:              uv,
		AvgResponseTime: avgResponseTime,
		Source:          source,
		TopArticles:     topArticles,
	}

	_, err = coll.UpdateOne(ctx,
		bson.M{"date": date},
		bson.M{"$set": doc},
		options.Update().SetUpsert(true),
	)

	return err
}

// RunAggregationForYesterday is a convenience function that aggregates yesterday's data.
func RunAggregationForYesterday(ctx context.Context, db *mongo.Database) error {
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	return AggregateDaily(ctx, db, yesterday)
}
