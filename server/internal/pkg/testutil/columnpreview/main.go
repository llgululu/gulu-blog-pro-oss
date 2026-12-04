package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/jwt"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/router"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	testMongoURI := os.Getenv("GULU_TEST_MONGO_URI")
	if testMongoURI == "" {
		panic("GULU_TEST_MONGO_URI is required; application configuration is never read")
	}
	fixtureFile := os.Getenv("GULU_COLUMNS_FIXTURE_FILE")
	if fixtureFile == "" {
		fixtureFile = "/tmp/gulu-columns-fixture.json"
	}
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(testMongoURI))
	if err != nil {
		panic(err)
	}
	db := client.Database("gulu_columns_preview_" + primitive.NewObjectID().Hex())
	if err := database.CreateIndexes(ctx, db); err != nil {
		panic(err)
	}
	if err := database.SeedNavMenus(ctx, db); err != nil {
		panic(err)
	}
	for key, value := range map[string]string{"site_name": "咕噜博客", "site_description": "记录技术，也记录思考", "site_url": "http://127.0.0.1:5186", "author_name": "咕噜", "comment_enabled": "false"} {
		db.Collection("site_config").InsertOne(ctx, bson.M{"key": key, "value": value})
	}
	ar := repository.NewArticleRepository(db)
	ids := []primitive.ObjectID{}
	for i := 0; i < 34; i++ {
		a := &model.Article{Title: fmt.Sprintf("Go 博客实践 · 第 %02d 篇", i+1), Slug: fmt.Sprintf("chapter-%02d", i+1), Summary: "从一个可运行的示例开始，把项目一步步做完整。", ContentMD: "## 准备环境\n\n这是一篇用于专栏验收的文章。\n\n## 运行服务\n\n保持文章独立，同时按专栏顺序连续阅读。", ContentHTML: "<h2 id=\"准备环境\">准备环境</h2><p>这是一篇用于专栏验收的文章。</p><h2 id=\"运行服务\">运行服务</h2><p>保持文章独立，同时按专栏顺序连续阅读。</p>", Status: "published", Tags: []string{}}
		if i == 0 {
			a.Title = "环境与项目初始化"
		}
		if i == 1 {
			a.Hidden = true
		}
		if i == 3 {
			a.Status = "draft"
		}
		if i == 33 {
			hash, _ := bcrypt.GenerateFromPassword([]byte("columns-test"), bcrypt.MinCost)
			a.Password = string(hash)
			a.IsEncrypted = true
		}
		if err := ar.Create(ctx, a); err != nil {
			panic(err)
		}
		ids = append(ids, a.ID)
	}
	cr := repository.NewColumnRepository(db)
	tutorial := &model.Column{Name: "从零搭建 Go 博客", Slug: "go-blog", Description: "从环境搭建到部署上线，把零散知识串成一条完整的实践路线。", Kind: "tutorial", Status: "published", Progress: "ongoing", ArticleIDs: ids}
	collection := &model.Column{Name: "工程实践手记", Slug: "engineering", Description: "写代码之外，关于设计、部署和维护的实践记录。", Kind: "collection", Status: "published", Progress: "ongoing", ArticleIDs: []primitive.ObjectID{ids[2], ids[0], ids[33]}}
	for _, col := range []*model.Column{tutorial, collection, {Name: "待发布专题", Slug: "draft-series", Kind: "tutorial", Status: "draft", Progress: "ongoing", ArticleIDs: []primitive.ObjectID{ids[0]}}} {
		if err := cr.Create(ctx, col); err != nil {
			panic(err)
		}
	}
	cfg := &config.Config{GinMode: "test", JWTSecret: "isolated-column-browser-test-only", UploadDir: "/tmp/gulu-columns-preview-uploads", CORSAllowedOrigins: "http://127.0.0.1:5186"}
	os.MkdirAll(cfg.UploadDir, 0700)
	token, _ := jwt.GenerateAccessToken(primitive.NewObjectID().Hex(), cfg.JWTSecret, 6*time.Hour)
	info, _ := json.Marshal(map[string]interface{}{"token": token, "tutorial": tutorial.ID.Hex(), "collection": collection.ID.Hex(), "articles": ids})
	os.WriteFile(fixtureFile, info, 0600)
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: time.Millisecond, ReadTimeout: time.Millisecond})
	srv := &http.Server{Addr: "127.0.0.1:28184", Handler: router.SetupRouter(cfg, db, rdb)}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
	fmt.Println("isolated column preview ready on 28184")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(cleanup)
	db.Drop(cleanup)
	client.Disconnect(cleanup)
	rdb.Close()
}
