package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

func TestCommentsRespectArticleVisibilityAndPassword(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	articles := repository.NewArticleRepository(db)
	comments := repository.NewCommentRepository(db)
	svc := NewCommentService(comments, articles)
	hash, err := bcrypt.GenerateFromPassword([]byte("test-only-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	cases := []struct {
		name string
		article model.Article
		password string
		status int
	}{
		{"public", model.Article{Status: "published"}, "", 0},
		{"draft", model.Article{Status: "draft"}, "", 404},
		{"hidden", model.Article{Status: "published", Hidden: true}, "", 404},
		{"deleted", model.Article{Status: "published", DeletedAt: &now}, "", 404},
		{"locked", model.Article{Status: "published", IsEncrypted: true, Password: string(hash)}, "", 403},
		{"wrong-password", model.Article{Status: "published", IsEncrypted: true, Password: string(hash)}, "wrong", 403},
		{"unlocked", model.Article{Status: "published", IsEncrypted: true, Password: string(hash)}, "test-only-password", 0},
		{"legacy-locked", model.Article{Status: "published", Password: string(hash)}, "", 403},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.article
			a.Title = tc.name
			a.Slug = tc.name
			if err := articles.Create(ctx, &a); err != nil { t.Fatal(err) }
			comment := &model.Comment{ArticleID: a.ID, Nickname: "Reader", Email: "private@example.invalid", Content: "approved comment", Status: "approved"}
			if err := comments.Create(ctx, comment); err != nil { t.Fatal(err) }
			list, err := svc.GetByArticle(ctx, a.ID, tc.password)
			if tc.status != 0 {
				var app *response.AppError
				if !errors.As(err, &app) || app.HTTPStatus != tc.status { t.Fatalf("expected %d, got %v", tc.status, err) }
				if _, err := svc.Create(ctx, a.ID, &model.CreateCommentRequest{Nickname: "Reader", Content: "new comment"}, tc.password); err == nil { t.Fatal("unauthorized comment submission allowed") }
				return
			}
			if err != nil || len(list) != 1 { t.Fatalf("authorized comments unavailable: %v", err) }
			encoded, err := json.Marshal(list)
			if err != nil { t.Fatal(err) }
			if strings.Contains(string(encoded), "private@example.invalid") || strings.Contains(string(encoded), `"email"`) { t.Fatal("commenter email exposed") }
		})
	}
}
