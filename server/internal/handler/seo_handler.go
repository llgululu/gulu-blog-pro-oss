package handler

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

type SEOHandler struct {
	db *mongo.Database
}

func NewSEOHandler(db *mongo.Database) *SEOHandler {
	return &SEOHandler{db: db}
}

func (h *SEOHandler) getSiteURL(c *gin.Context) string {
	var cfg model.SiteConfig
	err := h.db.Collection(model.SiteConfigCollection).FindOne(
		c.Request.Context(), bson.M{"key": "site_url"},
	).Decode(&cfg)
	if err != nil {
		return ""
	}
	return strings.TrimRight(cfg.Value, "/")
}

func (h *SEOHandler) Sitemap(c *gin.Context) {
	siteURL := h.getSiteURL(c)

	cursor, err := h.db.Collection(model.ArticleCollection).Find(c.Request.Context(),
		bson.M{"status": "published", "deleted_at": nil, "hidden": bson.M{"$ne": true}})
	if err != nil {
		c.String(http.StatusInternalServerError, "error")
		return
	}
	defer cursor.Close(c.Request.Context())

	var articles []model.Article
	if err := cursor.All(c.Request.Context(), &articles); err != nil { c.String(http.StatusInternalServerError, "error"); return }
	columnCursor, err := h.db.Collection(model.ColumnCollection).Find(c.Request.Context(), bson.M{"status":"published"})
	if err != nil { c.String(http.StatusInternalServerError, "error"); return }
	defer columnCursor.Close(c.Request.Context())
	var columns []model.Column
	if err := columnCursor.All(c.Request.Context(), &columns); err != nil { c.String(http.StatusInternalServerError, "error"); return }

	xml := `<?xml version="1.0" encoding="UTF-8"?>` + "\n"
	xml += `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n"

	// 稳定页面：首页与主要入口
	staticPages := []struct {
		Path       string
		Priority   string
		Changefreq string
	}{
		{"/", "1.0", "daily"},
		{"/articles", "0.9", "daily"},
		{"/columns", "0.7", "weekly"},
		{"/categories", "0.6", "weekly"},
		{"/tags", "0.6", "weekly"},
		{"/about", "0.6", "monthly"},
	}
	for _, pg := range staticPages {
		xml += fmt.Sprintf("  <url>\n    <loc>%s%s</loc>\n    <changefreq>%s</changefreq>\n    <priority>%s</priority>\n  </url>\n",
			html.EscapeString(siteURL), html.EscapeString(pg.Path), pg.Changefreq, pg.Priority)
	}

	// 文章页：带 lastmod
	for _, a := range articles {
		xml += fmt.Sprintf("  <url>\n    <loc>%s/article/%s</loc>\n    <lastmod>%s</lastmod>\n    <changefreq>weekly</changefreq>\n    <priority>0.8</priority>\n  </url>\n",
			html.EscapeString(siteURL), html.EscapeString(a.Slug), a.UpdatedAt.Format("2006-01-02"))
	}

	for _, col := range columns {
		xml += fmt.Sprintf("  <url><loc>%s/columns/%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>0.7</priority></url>\n", html.EscapeString(siteURL), html.EscapeString(col.Slug), col.UpdatedAt.Format("2006-01-02"))
	}
	xml += "</urlset>"
	c.Data(http.StatusOK, "application/xml", []byte(xml))
}

func (h *SEOHandler) Robots(c *gin.Context) {
	siteURL := h.getSiteURL(c)
	sitemapLine := ""
	if siteURL != "" {
		sitemapLine = fmt.Sprintf("\nSitemap: %s/sitemap.xml", siteURL)
	}
	c.String(http.StatusOK, "User-agent: *\nAllow: /\nDisallow: /admin/\nDisallow: /api/%s\n", sitemapLine)
}
