package service

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestArticleSummaryGeneratedOnCreateAndUpdate(t *testing.T) {
	ctx, coll, _, svc := pinningStore(t)
	for _, tc := range []struct{ name, summary, content, want string }{
		{"empty", "", "# 标题\n\n这是 **正文**，访问[链接](https://example.com)。", "标题 这是 正文，访问链接。"},
		{"whitespace", " \n ", "你好 &amp; 世界", "你好 & 世界"},
		{"manual", "手动摘要", "这是另一段正文", "手动摘要"},
		{"unicode", "", strings.Repeat("中🙂", 150), strings.Repeat("中🙂", 100)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(map[string]string{"title": tc.name, "slug": tc.name, "content": tc.content, "summary": tc.summary, "status": "published"})
			var req model.CreateArticleRequest
			if err := json.Unmarshal(body, &req); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Create(ctx, &req); err != nil {
				t.Fatal(err)
			}
			var a model.Article
			if err := coll.FindOne(ctx, bson.M{"slug": tc.name}).Decode(&a); err != nil {
				t.Fatal(err)
			}
			if a.Summary != tc.want {
				t.Errorf("created summary=%q, want %q", a.Summary, tc.want)
			}
			if !utf8.ValidString(a.Summary) {
				t.Error("invalid UTF-8 summary")
			}
			emptySummary := ""
			content := "更新后的 **正文**"
			update := model.UpdateArticleRequest{Title: &req.Title, Content: &content, Summary: &emptySummary, Status: &req.Status}
			if _, err := svc.Update(ctx, a.ID, &update); err != nil {
				t.Fatal(err)
			}
			if err := coll.FindOne(ctx, bson.M{"_id": a.ID}).Decode(&a); err != nil {
				t.Fatal(err)
			}
			if a.Summary != "更新后的 正文" {
				t.Errorf("updated summary=%q", a.Summary)
			}
		})
	}
}

func TestEncryptedArticleDoesNotAutoExposeSummary(t *testing.T) {
	ctx, coll, _, svc := pinningStore(t)
	id := primitive.NewObjectID()
	req := model.CreateArticleRequest{Title: "private", Slug: "private", Content: "保密内容", Status: "published", Password: "secret"}
	if _, err := svc.Create(ctx, &req); err != nil {
		t.Fatal(err)
	}
	var a model.Article
	if err := coll.FindOne(ctx, bson.M{"slug": "private"}).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if a.Summary != "" {
		t.Errorf("encrypted content exposed: %q", a.Summary)
	}
	id = a.ID
	update := model.UpdateArticleRequest{Title: &req.Title, Content: &req.Content, Status: &req.Status, Password: &req.Password}
	if _, err := svc.Update(ctx, id, &update); err != nil {
		t.Fatal(err)
	}
	if err := coll.FindOne(ctx, bson.M{"_id": id}).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if a.Summary != "" {
		t.Errorf("encrypted update exposed: %q", a.Summary)
	}
}

func TestOmittedSummaryDuringUpdatePreservesManualExcerpt(t *testing.T) {
	ctx, coll, _, svc := pinningStore(t)
	id := seedPinArticle(t, ctx, coll, "manual-existing", false, 100, bson.M{"summary": "保留手写摘要"})
	var req model.UpdateArticleRequest
	if err := json.Unmarshal([]byte(`{"title":"manual-existing","content":"修改后的正文","status":"published"}`), &req); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(ctx, id, &req); err != nil {
		t.Fatal(err)
	}
	if got := readPinDocument(t, ctx, coll, id)["summary"]; got != "保留手写摘要" {
		t.Errorf("omitted summary overwrote manual excerpt: %v", got)
	}
}
