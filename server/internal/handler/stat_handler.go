package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/stats"
)

type StatHandler struct {
	db *mongo.Database
}

func NewStatHandler(db *mongo.Database) *StatHandler {
	return &StatHandler{db: db}
}

func (h *StatHandler) GetTrend(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days <= 0 || days > 90 {
		days = 7
	}

	opts := options.Find().SetSort(bson.D{{Key: "date", Value: -1}}).SetLimit(int64(days))
	cursor, err := h.db.Collection(model.StatisticsDailyCollection).Find(c.Request.Context(), bson.M{}, opts)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, "获取统计数据失败")
		return
	}
	defer cursor.Close(c.Request.Context())

	var stats []model.StatisticsDaily
	cursor.All(c.Request.Context(), &stats)

	// Build frontend-expected format: { summary, trend }
	var totalPV, totalUV int64
	trend := make([]gin.H, 0, len(stats))
	for i := len(stats) - 1; i >= 0; i-- {
		s := stats[i]
		totalPV += s.PV
		totalUV += s.UV
		trend = append(trend, gin.H{
			"date": s.Date,
			"pv":   s.PV,
			"uv":   s.UV,
		})
	}

	avgPV := int64(0)
	avgUV := int64(0)
	if len(stats) > 0 {
		avgPV = totalPV / int64(len(stats))
		avgUV = totalUV / int64(len(stats))
	}

	result := gin.H{
		"summary": gin.H{
			"total_pv": totalPV,
			"total_uv": totalUV,
			"avg_pv":   avgPV,
			"avg_uv":   avgUV,
		},
		"trend": trend,
	}
	response.Success(c, result)
}

func (h *StatHandler) GetHotArticles(c *gin.Context) {
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "10"), 10, 64)
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	days, _ := strconv.ParseInt(c.DefaultQuery("days", "7"), 10, 64)
	if days <= 0 || days > 90 {
		days = 7
	}
	since := time.Now().AddDate(0, 0, -int(days))

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{
			{Key: "created_at", Value: bson.D{{Key: "$gte", Value: since}}},
			{Key: "path", Value: primitive.Regex{Pattern: "^/article/", Options: ""}},
		}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$path"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}}}},
		bson.D{{Key: "$limit", Value: limit}},
	}

	cursor, err := h.db.Collection(model.PageviewCollection).Aggregate(c.Request.Context(), pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, "获取热门文章失败")
		return
	}
	defer cursor.Close(c.Request.Context())

	var grouped []struct {
		Path  string `bson:"_id"`
		Count int64 `bson:"count"`
	}
	cursor.All(c.Request.Context(), &grouped)

	// Resolve each front article page path (/article/<slug>) to its article so
	// the response carries article id/title/views instead of raw paths.
	articleColl := h.db.Collection(model.ArticleCollection)
	articles := make([]model.TopArticle, 0, len(grouped))
	for _, g := range grouped {
		slug := strings.TrimPrefix(g.Path, "/article/")
		slug = strings.Split(slug, "/")[0]
		if slug == "" {
			continue
		}
		var a model.Article
		if err := articleColl.FindOne(c.Request.Context(), bson.M{"slug": slug}).Decode(&a); err != nil {
			continue
		}
		articles = append(articles, model.TopArticle{
			ArticleID: a.ID,
			Title:     a.Title,
			Views:     g.Count,
		})
	}
	response.Success(c, articles)
}

func (h *StatHandler) GetSource(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days <= 0 || days > 90 {
		days = 7
	}

	since := time.Now().AddDate(0, 0, -days)
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{
			{Key: "created_at", Value: bson.D{{Key: "$gte", Value: since}}},
		}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{
				{Key: "internal", Value: "$internal"},
				{Key: "referer", Value: "$referer"},
			}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := h.db.Collection(model.PageviewCollection).Aggregate(c.Request.Context(), pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, "获取来源统计失败")
		return
	}
	defer cursor.Close(c.Request.Context())

	var grouped []struct {
		ID struct {
			Internal bool   `bson:"internal"`
			Referer  string `bson:"referer"`
		} `bson:"_id"`
		Count int64 `bson:"count"`
	}
	cursor.All(c.Request.Context(), &grouped)

	// 与每日聚合共用同一套来源分类（搜索引擎域名表 + 站内识别）。
	var source model.TrafficSource
	for _, g := range grouped {
		switch stats.ClassifyReferer(g.ID.Referer, g.ID.Internal) {
		case stats.SourceSearch:
			source.SearchEngine += g.Count
		case stats.SourceDirect:
			source.Direct += g.Count
		case stats.SourceInternal:
			source.Internal += g.Count
		default:
			source.External += g.Count
		}
	}
	// Build frontend-expected format: [{ source, count, percentage }]
	total := source.Direct + source.SearchEngine + source.External + source.Internal
	items := []gin.H{}
	if total == 0 {
		total = 1 // avoid division by zero
	}
	if source.SearchEngine > 0 {
		items = append(items, gin.H{"source": "搜索引擎", "count": source.SearchEngine, "percentage": float64(source.SearchEngine) * 100 / float64(total)})
	}
	if source.Direct > 0 {
		items = append(items, gin.H{"source": "直接访问", "count": source.Direct, "percentage": float64(source.Direct) * 100 / float64(total)})
	}
	if source.External > 0 {
		items = append(items, gin.H{"source": "外部链接", "count": source.External, "percentage": float64(source.External) * 100 / float64(total)})
	}
	if source.Internal > 0 {
		items = append(items, gin.H{"source": "站内浏览", "count": source.Internal, "percentage": float64(source.Internal) * 100 / float64(total)})
	}
	response.Success(c, items)
}

// GetRecentVisits returns the most recently accessed articles within a given
// time window. Each article appears at most once (deduplicated, latest visit kept).
// GET /api/admin/stats/recent-visits?hours=1&limit=5
func (h *StatHandler) GetRecentVisits(c *gin.Context) {
	hours, _ := strconv.ParseInt(c.DefaultQuery("hours", "1"), 10, 64)
	if hours <= 0 || hours > 24 {
		hours = 1
	}
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "5"), 10, 64)
	if limit <= 0 || limit > 50 {
		limit = 5
	}

	since := time.Now().Add(-time.Duration(hours) * time.Hour)

	// Use aggregation to group by article page path (dedup), keeping the latest visit time.
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{
			{Key: "created_at", Value: bson.D{{Key: "$gte", Value: since}}},
			{Key: "path", Value: primitive.Regex{Pattern: "^/article/", Options: ""}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$path"},
			{Key: "visited_at", Value: bson.D{{Key: "$first", Value: "$created_at"}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "visited_at", Value: -1}}}},
		bson.D{{Key: "$limit", Value: limit}},
	}

	cursor, err := h.db.Collection(model.PageviewCollection).Aggregate(c.Request.Context(), pipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, "获取最近访问失败")
		return
	}
	defer cursor.Close(c.Request.Context())

	var grouped []struct {
		Path      string    `bson:"_id"`
		VisitedAt time.Time `bson:"visited_at"`
	}
	cursor.All(c.Request.Context(), &grouped)

	articleColl := h.db.Collection(model.ArticleCollection)
	type recentVisit struct {
		ArticleID string `json:"article_id"`
		Title     string `json:"title"`
		VisitedAt string `json:"visited_at"`
	}
	visits := make([]recentVisit, 0, len(grouped))
	for _, g := range grouped {
		slug := strings.TrimPrefix(g.Path, "/article/")
		slug = strings.Split(slug, "/")[0]
		if slug == "" {
			continue
		}
		var a model.Article
		if err := articleColl.FindOne(c.Request.Context(), bson.M{"slug": slug}).Decode(&a); err != nil {
			continue
		}
		visits = append(visits, recentVisit{
			ArticleID: a.ID.Hex(),
			Title:     a.Title,
			VisitedAt: g.VisitedAt.UTC().Format(time.RFC3339),
		})
	}
	response.Success(c, visits)
}

// GetArticleSummary returns article analytics: counts, word total, category
// and tag distributions.
// GET /api/admin/stats/article-summary
func (h *StatHandler) GetArticleSummary(c *gin.Context) {
	ctx := c.Request.Context()
	articleColl := h.db.Collection(model.ArticleCollection)
	catColl := h.db.Collection(model.CategoryCollection)
	filter := bson.M{"status": "published", "deleted_at": nil, "hidden": bson.M{"$ne": true}}

	// Article count.
	articleCount, _ := articleColl.CountDocuments(ctx, filter)

	var topArticles interface{}
	var monthly []gin.H

	// Total words via aggregation ($strLenCP on content_md).
	wordPipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: filter}},
		bson.D{{Key: "$project", Value: bson.D{
			{Key: "len", Value: bson.D{{Key: "$strLenCP", Value: "$content_md"}}},
		}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "total", Value: bson.D{{Key: "$sum", Value: "$len"}}},
		}}},
	}
	wordCursor, err := articleColl.Aggregate(ctx, wordPipeline)
	var totalWords int64
	if err == nil {
		var wordResult []struct {
			Total int64 `bson:"total"`
		}
		wordCursor.All(ctx, &wordResult)
		if len(wordResult) > 0 {
			totalWords = wordResult[0].Total
		}
		wordCursor.Close(ctx)
	}

	// Category distribution: group articles by category_id, resolve names.
	catPipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: filter}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$category_id"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}
	catCursor, err := articleColl.Aggregate(ctx, catPipeline)
	type catGroup struct {
		ID    primitive.ObjectID `bson:"_id"`
		Count int64              `bson:"count"`
	}
	var catGroups []catGroup
	if err == nil {
		catCursor.All(ctx, &catGroups)
		catCursor.Close(ctx)
	}

	// Resolve category names.
	type nameCount struct {
		Name  string `json:"name"`
		Count int64  `json:"count"`
	}
	categories := make([]nameCount, 0, len(catGroups))
	for _, g := range catGroups {
		if g.ID.IsZero() {
			continue
		}
		var cat model.Category
		if err := catColl.FindOne(ctx, bson.M{"_id": g.ID}).Decode(&cat); err != nil {
			continue
		}
		categories = append(categories, nameCount{Name: cat.Name, Count: g.Count})
	}

	// Tag distribution: unwind tags array, group by tag name.
	tagPipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: filter}},
		bson.D{{Key: "$unwind", Value: "$tags"}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tags"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}}}},
	}
	tagCursor, err := articleColl.Aggregate(ctx, tagPipeline)
	type tagGroup struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	var tagGroups []tagGroup
	if err == nil {
		tagCursor.All(ctx, &tagGroups)
		tagCursor.Close(ctx)
	}

	tagColl := h.db.Collection(model.TagCollection)
	tags := make([]nameCount, 0, len(tagGroups))
	for _, g := range tagGroups {
		if g.ID == "" {
			continue
		}
		name := g.ID
		if oid, err := primitive.ObjectIDFromHex(g.ID); err == nil {
			var t model.Tag
			if err := tagColl.FindOne(ctx, bson.M{"_id": oid}).Decode(&t); err == nil {
				name = t.Name
			}
		}
		tags = append(tags, nameCount{Name: name, Count: g.Count})
	}

	// 互动榜：按点赞数取前 5 篇已发布文章（含阅读/评论数）
	type engagementRow struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Views   int64  `json:"views"`
		Likes   int64  `json:"likes"`
		Comment int64  `json:"comments"`
	}
	engCursor, err := articleColl.Find(ctx, filter,
		options.Find().SetSort(bson.D{{Key: "like_count", Value: -1}}).SetLimit(5).
			SetProjection(bson.M{"title": 1, "views": 1, "like_count": 1, "comment_count": 1}))
	if err == nil {
		var engRaw []struct {
			ID           primitive.ObjectID `bson:"_id"`
			Title        string             `bson:"title"`
			Views        int64              `bson:"views"`
			Likes        int64              `bson:"like_count"`
			CommentCount int64              `bson:"comment_count"`
		}
		engCursor.All(ctx, &engRaw)
		engCursor.Close(ctx)
		topEngagement := make([]engagementRow, 0, len(engRaw))
		for _, a := range engRaw {
			topEngagement = append(topEngagement, engagementRow{
				ID: a.ID.Hex(), Title: a.Title, Views: a.Views, Likes: a.Likes, Comment: a.CommentCount,
			})
		}
		topArticles = topEngagement
	}

	// 创作节奏：近 12 个月每月发文数
	monthlyCursor, err := articleColl.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$match", Value: filter}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.M{"$dateToString": bson.M{"format": "%Y-%m", "date": "$created_at"}}},
			{Key: "count", Value: bson.M{"$sum": 1}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
	})
	if err == nil {
		var rawMonthly []struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		monthlyCursor.All(ctx, &rawMonthly)
		monthlyCursor.Close(ctx)
		if len(rawMonthly) > 12 {
			rawMonthly = rawMonthly[len(rawMonthly)-12:]
		}
		monthly = make([]gin.H, 0, len(rawMonthly))
		for _, m := range rawMonthly {
			monthly = append(monthly, gin.H{"month": m.ID, "count": m.Count})
		}
	}

	response.Success(c, gin.H{
		"article_count":  articleCount,
		"total_words":    totalWords,
		"category_count": len(categories),
		"tag_count":      len(tags),
		"categories":     categories,
		"tags":           tags,
		"top_articles":   topArticles,
		"monthly":        monthly,
	})
}

// GetSummary returns aggregate stats: total PV/UV and per-article peaks.
// GET /api/admin/stats/summary
func (h *StatHandler) GetSummary(c *gin.Context) {
	ctx := c.Request.Context()
	coll := h.db.Collection(model.PageviewCollection)

	// Total PV (all pageviews).
	totalPV, _ := coll.CountDocuments(ctx, bson.M{})

	// Total UV (distinct anonymous visitor ids).
	uvResults, _ := coll.Distinct(ctx, "visitor_id", bson.M{})
	totalUV := int64(len(uvResults))

	// Per-article PV grouped by front article page path.
	articleFilter := bson.D{{Key: "path", Value: primitive.Regex{Pattern: "^/article/", Options: ""}}}

	pvPipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: articleFilter}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$path"},
			{Key: "pv", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "pv", Value: -1}}}},
		bson.D{{Key: "$limit", Value: 1}},
	}
	pvCursor, err := coll.Aggregate(ctx, pvPipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, "获取统计汇总失败")
		return
	}
	defer pvCursor.Close(ctx)
	var pvTop []struct {
		Path string `bson:"_id"`
		PV   int64  `bson:"pv"`
	}
	pvCursor.All(ctx, &pvTop)
	maxArticlePV := int64(0)
	if len(pvTop) > 0 {
		maxArticlePV = pvTop[0].PV
	}

	// Per-article UV (distinct visitor ids per article page).
	uvPipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: articleFilter}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$path"},
			{Key: "vids", Value: bson.D{{Key: "$addToSet", Value: "$visitor_id"}}},
		}}},
		bson.D{{Key: "$project", Value: bson.D{
			{Key: "uv", Value: bson.D{{Key: "$size", Value: "$vids"}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "uv", Value: -1}}}},
		bson.D{{Key: "$limit", Value: 1}},
	}
	uvCursor, err := coll.Aggregate(ctx, uvPipeline)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, "获取统计汇总失败")
		return
	}
	defer uvCursor.Close(ctx)
	var uvTop []struct {
		UV int64 `bson:"uv"`
	}
	uvCursor.All(ctx, &uvTop)
	maxArticleUV := int64(0)
	if len(uvTop) > 0 {
		maxArticleUV = uvTop[0].UV
	}

	response.Success(c, gin.H{
		"total_pv":       totalPV,
		"total_uv":       totalUV,
		"max_article_pv": maxArticlePV,
		"max_article_uv": maxArticleUV,
	})
}

// GetLatestVisit returns the single most recent pageview entry.
// GET /api/admin/stats/latest-visit
func (h *StatHandler) GetLatestVisit(c *gin.Context) {
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})
	var pv model.Pageview
	if err := h.db.Collection(model.PageviewCollection).FindOne(c.Request.Context(), bson.M{}, opts).Decode(&pv); err != nil {
		// No visits yet
		response.Success(c, nil)
		return
	}
	response.Success(c, gin.H{
		"visited_at": pv.CreatedAt.UTC().Format(time.RFC3339),
		"url":        pv.Path,
	})
}

// RecordPageview receives front-end page view beacons with an anonymous
// visitor id, SPA navigation flag and the landing referer.
// POST /api/stats/pageview
func (h *StatHandler) RecordPageview(c *gin.Context) {
	var payload struct {
		Path      string `json:"path"`
		Referer   string `json:"referer"`
		VisitorID string `json:"vid"`
		Internal  bool   `json:"internal"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "参数错误")
		return
	}

	ua := c.Request.UserAgent()
	if stats.IsBotUA(ua) {
		// 爬虫与自动化工具不计入统计
		response.Success(c, nil)
		return
	}

	path := payload.Path
	if len(path) > 512 || !strings.HasPrefix(path, "/") {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "非法路径")
		return
	}
	vid := payload.VisitorID
	if len(vid) > 64 {
		vid = vid[:64]
	}
	if vid == "" {
		vid = "anon-" + c.ClientIP() // 兜底：前端未生成 ID 时按 IP 粗粒度去重
	}
	referer := payload.Referer
	if len(referer) > 2048 {
		referer = referer[:2048]
	}

	entry := model.Pageview{
		ID:        primitive.NewObjectID(),
		VisitorID: vid,
		Path:      path,
		Referer:   referer,
		Internal:  payload.Internal,
		UA:        ua,
		IP:        c.ClientIP(),
		CreatedAt: time.Now(),
	}

	select {
	case stats.PageviewChan <- entry:
	default:
		// Channel full, drop silently — 统计埋点不阻塞页面
	}

	response.Success(c, nil)
}
