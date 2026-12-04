package handler

import (
	"encoding/xml"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
)

func TestColumnSitemapIncludesOnlyPublishedColumns(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	if _, err := db.Collection(model.SiteConfigCollection).InsertOne(ctx, bson.M{"key": "site_url", "value": "https://example.test"}); err != nil {
		t.Fatal(err)
	}
	r := repository.NewColumnRepository(db)
	for _, c := range []*model.Column{{Name: "public", Slug: "public-series", Status: "published"}, {Name: "private", Slug: "private-series", Status: "draft"}} {
		if err := r.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/sitemap.xml", NewSEOHandler(db).Sitemap)
	res := httptest.NewRecorder()
	engine.ServeHTTP(res, httptest.NewRequest("GET", "/sitemap.xml", nil))
	var data struct {
		URLs []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(res.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, u := range data.URLs {
		paths[u.Loc] = true
		if strings.Contains(u.Loc, "?column=") {
			t.Fatal("context query in sitemap")
		}
	}
	if !paths["https://example.test/columns"] || !paths["https://example.test/columns/public-series"] || paths["https://example.test/columns/private-series"] {
		t.Fatalf("wrong sitemap: %s", res.Body.String())
	}
}
