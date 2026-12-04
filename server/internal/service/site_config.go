package service

import (
	"context"
	"encoding/json"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type SiteConfigService struct {
	configRepo *repository.SiteConfigRepository
}

func NewSiteConfigService(configRepo *repository.SiteConfigRepository) *SiteConfigService {
	return &SiteConfigService{configRepo: configRepo}
}

// Only browser-rendered configuration belongs here. New settings are private
// by default. In particular, push credentials, storage credentials and upload
// administration settings must never be added merely because the UI stores them.
var publicSiteConfigKeys = [...]string{
	"site_name", "site_description", "site_keywords", "site_url", "logo", "favicon",
	"author_name", "author_avatar", "author_bio", "author_tags", "about_content",
	"social_links", "external_links", "footer_text", "comment_enabled", "donate_visible",
	"icp_visible", "icp_number", "icp_link", "psb_number", "psb_link",
	// These are public browser analytics identifiers, not server API credentials.
	"baidu_tongji_enabled", "baidu_tongji_token", "google_analytics_enabled", "google_analytics_id",
	model.CustomizationConfigKey,
}

func publicSiteConfig(configs []model.SiteConfig) map[string]string {
	stored := make(map[string]string, len(configs))
	for _, config := range configs {
		stored[config.Key] = config.Value
	}
	result := make(map[string]string, len(publicSiteConfigKeys))
	for _, key := range publicSiteConfigKeys {
		if value, exists := stored[key]; exists {
			result[key] = value
		}
	}
	raw, exists := result[model.CustomizationConfigKey]
	result[model.CustomizationConfigKey] = publicCustomizationConfig(raw, exists)
	return result
}

func (s *SiteConfigService) GetPublic(ctx context.Context) (map[string]string, error) {
	configs, err := s.configRepo.FindByKeys(ctx, publicSiteConfigKeys[:])
	if err != nil {
		return nil, response.ErrInternal("获取站点配置失败")
	}
	// Enforce the allowlist again at serialization, even if a repository changes.
	return publicSiteConfig(configs), nil
}

func (s *SiteConfigService) GetAll(ctx context.Context) (map[string]string, error) {
	configs, err := s.configRepo.FindAll(ctx)
	if err != nil {
		return nil, response.ErrInternal("获取站点配置失败")
	}

	result := make(map[string]string)
	for _, c := range configs {
		result[c.Key] = c.Value
	}
	return result, nil
}

func (s *SiteConfigService) Update(ctx context.Context, configs map[string]string) error {
	if err := validateUploadConfig(configs); err != nil {
		return err
	}
	// Validate before writing any key, so invalid code configuration changes nothing.
	if raw, exists := configs[model.CustomizationConfigKey]; exists {
		if _, err := parseCustomizationConfig(raw); err != nil {
			return response.ErrBadRequest(err.Error())
		}
	}
	if raw, exists := configs["external_links"]; exists {
		if err := validateExternalLinks(raw); err != nil {
			return response.ErrBadRequest(err.Error())
		}
	}
	for key, value := range configs {
		if err := s.configRepo.Upsert(ctx, key, value); err != nil {
			return response.ErrInternal("更新配置失败")
		}
	}
	return nil
}

// Helper to extract typed config values
func GetString(m map[string]string, key string) string {
	return m[key]
}

func GetJSON(m map[string]string, key string, v interface{}) error {
	if m[key] == "" {
		return nil
	}
	return json.Unmarshal([]byte(m[key]), v)
}
