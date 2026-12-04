package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/jwt"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/router"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestColumnRoutesAndOldArticleRequests(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	if err := database.CreateIndexes(ctx, db); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{GinMode: "test", JWTSecret: "column-test-only-key", UploadDir: t.TempDir(), CORSAllowedOrigins: "http://localhost:5173"}
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: time.Millisecond, ReadTimeout: time.Millisecond})
	defer rdb.Close()
	engine := router.SetupRouter(cfg, db, rdb)
	token, err := jwt.GenerateAccessToken(primitive.NewObjectID().Hex(), cfg.JWTSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string, auth bool, want int) map[string]interface{} {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		}
		res := httptest.NewRecorder()
		engine.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: %d want %d: %s", method, path, res.Code, want, res.Body.String())
		}
		var result map[string]interface{}
		if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil {
			t.Fatalf("invalid envelope: %s", res.Body.String())
		}
		return result
	}
	empty := request("GET", "/api/columns", "", false, 200)["data"].(map[string]interface{})
	if len(empty["list"].([]interface{})) != 0 {
		t.Fatal("old database not empty")
	}
	request("POST", "/api/admin/columns", `{"name":"unauthorized"}`, false, 401)
	request("POST", "/api/admin/columns", `{"name":" "}`, true, 400)
	created := request("POST", "/api/admin/columns", `{"name":"Go 教程","slug":"go-series","status":"published"}`, true, 200)["data"].(map[string]interface{})
	id := created["id"].(string)
	aid := primitive.NewObjectID()
	_, err = db.Collection("articles").InsertOne(ctx, bson.M{"_id": aid, "title": "legacy", "slug": "旧链接", "status": "published", "content_md": "old", "tags": bson.A{}, "created_at": time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	request("PUT", "/api/admin/columns/"+id+"/articles/"+aid.Hex(), "", true, 200)
	request("PUT", "/api/admin/columns/"+id+"/articles/"+aid.Hex(), "", true, 200)
	request("PUT", "/api/admin/columns/"+id+"/articles", `{"article_ids":["`+aid.Hex()+`"],"revision":1}`, true, 409)
	request("PUT", "/api/admin/columns/bad/articles", `{"article_ids":[],"revision":1}`, true, 400)
	request("GET", "/api/columns/go-series/articles/"+aid.Hex()+"/navigation", "", false, 200)
	request("GET", "/api/articles/"+aid.Hex()+"/columns", "", false, 200)
	request("GET", "/api/articles/旧链接/columns", "", false, 200)
	for _, body := range []string{`{"title":"updated","content":"body"}`, `{"summary":"old autosave"}`} {
		request("PUT", "/api/admin/articles/"+aid.Hex(), body, true, 200)
	}
	dir := request("GET", "/api/admin/columns/"+id+"/articles", "", true, 200)["data"].(map[string]interface{})
	if dir["revision"] != float64(2) || len(dir["article_ids"].([]interface{})) != 1 {
		t.Fatalf("legacy update touched membership: %v", dir)
	}
	pub := request("GET", "/api/columns/go-series/articles?page_size=30", "", false, 200)["data"].(map[string]interface{})
	if pub["total"] != float64(1) {
		t.Fatalf("public directory: %v", pub)
	}
	request("GET", "/api/admin/articles/"+aid.Hex()+"/columns", "", true, 200)
	request("PUT", "/api/admin/columns/"+id, `{"status":"draft"}`, true, 200)
	request("GET", "/api/columns/go-series", "", false, 404)
	newArticle := request("POST", "/api/admin/articles", `{"title":"new draft","content":"## source\n\nbody","status":"draft"}`, true, 200)["data"].(map[string]interface{})
	createdID, parseErr := primitive.ObjectIDFromHex(newArticle["id"].(string))
	if parseErr != nil || createdID.IsZero() {
		t.Fatalf("new article returned unusable ID: %v", newArticle["id"])
	}
	editable := request("GET", "/api/admin/articles/"+createdID.Hex(), "", true, 200)["data"].(map[string]interface{})
	if editable["content"] != "## source\n\nbody" {
		t.Fatalf("editing endpoint lost Markdown source: %v", editable["content"])
	}
}
