package service

import (
	"encoding/json"
	"testing"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

func TestPublicSiteConfigRejectsPrivateAndUnknownFields(t *testing.T) {
	privateKeys := []string{
		"baidu_push_token", "s3_access_key", "s3_secret_key", "s3_endpoint",
		"s3_bucket", "s3_region", "s3_use_path_style", "admin_email",
		"upload_max_size", "upload_video_max_size", "upload_allowed_types", "image_storage_type",
		"image_compress_enabled", "image_watermark_text", "comment_review",
		"jwt_secret", "future_setting_without_public_review",
	}
	for _, value := range []string{"test-only-private-value", ""} {
		configs := []model.SiteConfig{
			{Key: "site_name", Value: "Public blog"},
			{Key: "comment_enabled", Value: "true"},
			{Key: "baidu_tongji_token", Value: "public-browser-site-id"},
			{Key: "external_links", Value: "[]"},
		}
		for _, key := range privateKeys {
			configs = append(configs, model.SiteConfig{Key: key, Value: value})
		}
		public := publicSiteConfig(configs)
		for _, key := range privateKeys {
			if _, exists := public[key]; exists {
				t.Errorf("private or unreviewed key exposed: %s", key)
			}
		}
		if public["site_name"] != "Public blog" || public["comment_enabled"] != "true" || public["external_links"] != "[]" {
			t.Fatal("public rendering configuration was lost")
		}
		if public["baidu_tongji_token"] != "public-browser-site-id" {
			t.Fatal("browser analytics identifier must remain public")
		}
	}
}

func TestPublicSiteConfigKeepsCustomizationBoundary(t *testing.T) {
	raw := `{"enabled":false,"html":"private disabled draft","css":"draft CSS","js":"draft JS"}`
	configs := []model.SiteConfig{{Key: model.CustomizationConfigKey, Value: raw}}
	public := publicSiteConfig(configs)
	var customization model.CustomizationConfig
	if err := json.Unmarshal([]byte(public[model.CustomizationConfigKey]), &customization); err != nil {
		t.Fatal(err)
	}
	if customization.Enabled || customization.HTML != "" || customization.CSS != "" || customization.JS != "" {
		t.Fatal("disabled customization code was exposed")
	}
	if configs[0].Value != raw {
		t.Fatal("public projection mutated the stored admin configuration")
	}
}

func TestSiteConfigServiceSeparatesPublicAndAdminResponses(t *testing.T) {
	ctx, db := testutil.Mongo(t)
	repo := repository.NewSiteConfigRepository(db)
	svc := NewSiteConfigService(repo)
	stored := map[string]string{
		"site_name":                            "Public blog",
		"baidu_push_token":                     "test-only-push-credential",
		"s3_secret_key":                        "test-only-storage-credential",
		"future_setting_without_public_review": "test-only-private-value",
	}
	for key, value := range stored {
		if err := repo.Upsert(ctx, key, value); err != nil {
			t.Fatal(err)
		}
	}
	public, err := svc.GetPublic(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if public["site_name"] != stored["site_name"] {
		t.Fatal("public name missing")
	}
	for _, key := range []string{"baidu_push_token", "s3_secret_key", "future_setting_without_public_review"} {
		if _, exists := public[key]; exists {
			t.Errorf("GetPublic exposed private key: %s", key)
		}
	}
	admin, err := svc.GetAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range stored {
		if admin[key] != value {
			t.Errorf("admin configuration changed for key: %s", key)
		}
	}
}

func TestPublicSiteConfigIncludesPoliceRegistration(t *testing.T) {
	configs := []model.SiteConfig{
		{Key: "icp_visible", Value: "true"},
		{Key: "psb_number", Value: "京公网安备11000000000000号"},
		{Key: "psb_link", Value: "https://example.test/registration"},
	}
	public := publicSiteConfig(configs)
	for _, config := range configs {
		if public[config.Key] != config.Value {
			t.Errorf("public registration field %s: got %q, want %q", config.Key, public[config.Key], config.Value)
		}
	}
}
