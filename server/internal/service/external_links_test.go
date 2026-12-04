package service

import (
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
	"testing"
)

func TestExternalLinksValidationIsAtomicAndKeepsLegacyConfig(t *testing.T) {
	ctx, coll, _, _ := pinningStore(t)
	repo := repository.NewSiteConfigRepository(coll.Database())
	svc := NewSiteConfigService(repo)
	legacy := `{"github":"https://github.com/example","email":"hello@example.com"}`
	if err := svc.Update(ctx, map[string]string{"social_links": legacy}); err != nil {
		t.Fatal(err)
	}
	good := `[{"id":"x","title":"自定义主页","url":"https://example.com","icon":"link"},{"id":"e","title":"Email","url":"mailto:hello@example.com","icon":"/uploads/mail.png"},{"id":"g","title":"GitHub","url":"https://github.com/example","icon":"si:github"}]`
	if err := svc.Update(ctx, map[string]string{"external_links": good}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`not-json`, `null`, `{}`, `[{}]`,
		`[{"id":"x","title":"X","url":"javascript:alert(1)"}]`,
		`[{"id":"x","title":"X","url":"https://"}]`,
		`[{"id":"x","title":"X","url":"mailto:"}]`,
		`[{"id":"x","title":"X","url":"https://example.com","icon":"data:image/svg+xml,test"}]`,
		`[{"id":"x","title":"X","url":"https://example.com"},{"id":"x","title":"Y","url":"https://example.com"}]`,
	} {
		if err := svc.Update(ctx, map[string]string{"external_links": bad, "author_name": "must not change"}); err == nil {
			t.Errorf("accepted invalid config %q", bad)
		}
		configs, err := svc.GetAll(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if configs["external_links"] != good || configs["social_links"] != legacy || configs["author_name"] != "" {
			t.Errorf("invalid update changed config: %#v", configs)
		}
	}
	if err := svc.Update(ctx, map[string]string{"external_links": "[]"}); err != nil {
		t.Fatal(err)
	}
	public, err := svc.GetPublic(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if public["external_links"] != "[]" || public["social_links"] != legacy {
		t.Error("empty external list did not preserve legacy config")
	}
	count, err := coll.Database().Collection(model.SiteConfigCollection).CountDocuments(ctx, bson.M{"key": "social_links"})
	if err != nil || count != 1 {
		t.Fatalf("legacy setting lost: %d, %v", count, err)
	}
}
