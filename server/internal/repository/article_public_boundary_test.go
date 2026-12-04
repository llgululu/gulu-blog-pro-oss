package repository

import (
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
)

func TestPublicArticleSearchCannotProbeProtectedContent(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := NewArticleRepository(db)
	articles := []*model.Article{
		{Title: "Ordinary", Slug: "ordinary", Status: "published", ContentMD: "public body marker", Summary: "public summary marker"},
		{Title: "Locked article", Slug: "locked", Status: "published", IsEncrypted: true, Password: "test-only-hash", ContentMD: "private body marker", Summary: "private summary marker"},
		{Title: "Legacy protected", Slug: "legacy", Status: "published", Password: "test-only-hash", ContentMD: "private body marker", Summary: "private summary marker"},
		{Title: "Hidden", Slug: "hidden", Status: "published", Hidden: true, ContentMD: "private body marker"},
		{Title: "Draft", Slug: "draft", Status: "draft", ContentMD: "private body marker"},
	}
	for _, article := range articles {
		if err := repo.Create(ctx, article); err != nil {
			t.Fatal(err)
		}
	}
	for _, keyword := range []string{"private body marker", "private summary marker", ".*"} {
		list, total, err := repo.FindPublished(ctx, 1, 20, "", "", keyword, "newest")
		if err != nil || total != 0 || len(list) != 0 {
			t.Fatalf("protected content or a regex pattern matched public search: keyword=%q total=%d err=%v", keyword, total, err)
		}
	}
	list, total, err := repo.FindPublished(ctx, 1, 20, "", "", "public body marker", "newest")
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != articles[0].ID {
		t.Fatalf("ordinary body search broke: total=%d err=%v", total, err)
	}
	list, _, err = repo.FindPublished(ctx, 1, 20, "", "", "", "newest")
	if err != nil {
		t.Fatal(err)
	}
	for _, article := range list {
		if article.ID == articles[1].ID || article.ID == articles[2].ID {
			if !article.IsEncrypted || article.Summary != "" {
				t.Fatal("protected or legacy-protected summary exposed")
			}
		}
	}
	admin, _, err := repo.FindAll(ctx, 1, 20, "all", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, article := range admin {
		if article.ID == articles[1].ID && article.Summary != "private summary marker" {
			t.Fatal("public filtering modified the administrator's summary")
		}
	}
}
