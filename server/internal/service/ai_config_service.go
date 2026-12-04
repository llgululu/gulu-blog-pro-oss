package service

import (
	"context"
	"errors"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"net/url"
	"strings"
)

var errAIRevision = repository.ErrAIRevision

type aiConfigStore interface {
	Load(context.Context) (model.AIConfig, error)
	Replace(context.Context, int64, model.AIConfig) (model.AIConfig, error)
}
type AIConfigService struct{ store aiConfigStore }

func NewAIConfigService(s aiConfigStore) *AIConfigService { return &AIConfigService{store: s} }

type AIModelInput struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Protocol        string  `json:"protocol"`
	BaseURL         string  `json:"base_url"`
	Model           string  `json:"model"`
	APIKey          *string `json:"api_key,omitempty"`
	ClearAPIKey     bool    `json:"clear_api_key,omitempty"`
	Enabled         bool    `json:"enabled"`
	MaxOutputTokens *int    `json:"max_output_tokens,omitempty"`
}
type AIConfigInput struct {
	Revision       int64          `json:"revision"`
	Enabled        bool           `json:"enabled"`
	DefaultModelID string         `json:"default_model_id"`
	Models         []AIModelInput `json:"models"`
}

// Explicit response allowlist: never embed the credential-bearing storage model.
type AIModelView struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Protocol        string `json:"protocol"`
	BaseURL         string `json:"base_url"`
	Model           string `json:"model"`
	Enabled         bool   `json:"enabled"`
	MaxOutputTokens int    `json:"max_output_tokens"`
	HasAPIKey       bool   `json:"has_api_key"`
	APIKeyMask      string `json:"api_key_mask"`
}
type AIConfigView struct {
	Revision       int64         `json:"revision"`
	Enabled        bool          `json:"enabled"`
	DefaultModelID string        `json:"default_model_id"`
	Models         []AIModelView `json:"models"`
}
type AIModelOption struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Model string `json:"model"`
}
type AIModelsView struct {
	Enabled        bool            `json:"enabled"`
	DefaultModelID string          `json:"default_model_id"`
	Models         []AIModelOption `json:"models"`
}

func aiConfigView(c model.AIConfig) AIConfigView {
	v := AIConfigView{Revision: c.Revision, Enabled: c.Enabled, DefaultModelID: c.DefaultModelID, Models: []AIModelView{}}
	for _, m := range c.Models {
		has := m.APIKey != ""
		m.APIKey = ""
		m.MaxOutputTokens = m.OutputTokenLimit()
		mask := ""
		if has {
			mask = "••••••••"
		}
		v.Models = append(v.Models, AIModelView{ID: m.ID, Name: m.Name, Protocol: m.Protocol, BaseURL: m.BaseURL, Model: m.Model, Enabled: m.Enabled, MaxOutputTokens: m.OutputTokenLimit(), HasAPIKey: has, APIKeyMask: mask})
	}
	return v
}
func (s *AIConfigService) Get(ctx context.Context) (AIConfigView, error) {
	c, e := s.store.Load(ctx)
	return aiConfigView(c), e
}
func validateAIModel(m model.AIModelConfig) error {
	if m.OutputTokenLimit() < 256 || m.OutputTokenLimit() > 262144 {
		return response.ErrBadRequest("最大输出 tokens 必须是 256 至 262144 的整数")
	}
	u, e := url.Parse(m.BaseURL)
	if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || u.RawQuery != "" || u.Fragment != "" {
		return response.ErrBadRequest("API 地址必须为不含凭据和查询参数的 HTTP(S) 地址")
	}
	if strings.TrimSpace(m.ID) == "" || strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Model) == "" || m.Protocol != "openai-compatible" {
		return response.ErrBadRequest("请填写配置名称、模型和兼容协议")
	}
	if len(m.Name) > 120 || len(m.ID) > 80 || len(m.Model) > 160 || len(m.BaseURL) > 2048 || len(m.APIKey) > 4096 {
		return response.ErrBadRequest("模型配置字段过长")
	}
	return nil
}
func mergeAIModel(in AIModelInput, old []model.AIModelConfig) (model.AIModelConfig, error) {
	m := model.AIModelConfig{ID: in.ID, Name: strings.TrimSpace(in.Name), Protocol: in.Protocol, BaseURL: strings.TrimRight(strings.TrimSpace(in.BaseURL), "/"), Model: strings.TrimSpace(in.Model), Enabled: in.Enabled}
	for _, v := range old {
		if v.ID == in.ID {
			if v.APIKey != "" && strings.TrimRight(strings.TrimSpace(v.BaseURL), "/") != m.BaseURL && in.APIKey == nil && !in.ClearAPIKey {
				return m, response.ErrBadRequest("修改 API 地址后请重新填写 API Key，已保存密钥不会自动转发到新地址")
			}
			m.APIKey = v.APIKey
			m.MaxOutputTokens = v.MaxOutputTokens
		}
	}
	if in.MaxOutputTokens != nil {
		if *in.MaxOutputTokens < 256 || *in.MaxOutputTokens > 262144 {
			return m, response.ErrBadRequest("最大输出 tokens 必须是 256 至 262144 的整数")
		}
		m.MaxOutputTokens = *in.MaxOutputTokens
	}
	if in.ClearAPIKey && in.APIKey != nil {
		return m, response.ErrBadRequest("清除密钥不能同时输入新密钥")
	}
	if in.ClearAPIKey {
		m.APIKey = ""
	}
	if in.APIKey != nil {
		key := strings.TrimSpace(*in.APIKey)
		if key == "" || strings.ContainsAny(key, "•*\r\n") {
			return m, response.ErrBadRequest("请输入真实 API Key，不能使用脱敏占位符")
		}
		m.APIKey = key
	}
	return m, validateAIModel(m)
}
func (s *AIConfigService) Update(ctx context.Context, in AIConfigInput) (AIConfigView, error) {
	old, e := s.store.Load(ctx)
	if e != nil {
		return AIConfigView{}, e
	}
	if in.Revision != old.Revision {
		return AIConfigView{}, response.ErrConflict("AI 配置已更新，请重新读取后保存")
	}
	if len(in.Models) > 30 {
		return AIConfigView{}, response.ErrBadRequest("最多保存 30 个模型配置")
	}
	next := model.AIConfig{Enabled: in.Enabled, DefaultModelID: in.DefaultModelID, Models: []model.AIModelConfig{}}
	seen := map[string]bool{}
	validDefault := false
	for _, input := range in.Models {
		m, e := mergeAIModel(input, old.Models)
		if e != nil {
			return AIConfigView{}, e
		}
		if seen[m.ID] {
			return AIConfigView{}, response.ErrBadRequest("模型配置 ID 重复")
		}
		seen[m.ID] = true
		if m.Enabled && m.APIKey == "" {
			return AIConfigView{}, response.ErrBadRequest("启用的模型必须配置 API Key")
		}
		if m.ID == in.DefaultModelID && m.Enabled && m.APIKey != "" {
			validDefault = true
		}
		next.Models = append(next.Models, m)
	}
	if (in.Enabled || in.DefaultModelID != "") && !validDefault {
		return AIConfigView{}, response.ErrBadRequest("请选择已启用且配置完整的默认模型")
	}
	saved, e := s.store.Replace(ctx, in.Revision, next)
	if errors.Is(e, errAIRevision) {
		e = response.ErrConflict("AI 配置已更新，请重新读取后保存")
	}
	return aiConfigView(saved), e
}
func (s *AIConfigService) Resolve(ctx context.Context, id string) (model.AIModelConfig, error) {
	m, _, err := s.ResolveVersioned(ctx, id)
	return m, err
}

// Resolve credentials and revision from the same store snapshot.
func (s *AIConfigService) ResolveVersioned(ctx context.Context, id string) (model.AIModelConfig, int64, error) {
	c, e := s.store.Load(ctx)
	if e != nil {
		return model.AIModelConfig{}, 0, e
	}
	if !c.Enabled {
		return model.AIModelConfig{}, c.Revision, response.ErrBadRequest("AI 创作尚未启用")
	}
	for _, m := range c.Models {
		if m.ID == id && m.Enabled && m.APIKey != "" {
			return m, c.Revision, nil
		}
	}
	return model.AIModelConfig{}, c.Revision, response.ErrBadRequest("所选模型不可用，请重新选择")
}
func (s *AIConfigService) Models(ctx context.Context) (AIModelsView, error) {
	c, e := s.store.Load(ctx)
	v := AIModelsView{Enabled: c.Enabled, DefaultModelID: c.DefaultModelID, Models: []AIModelOption{}}
	for _, m := range c.Models {
		if m.Enabled && m.APIKey != "" {
			v.Models = append(v.Models, AIModelOption{m.ID, m.Name, m.Model})
		}
	}
	return v, e
}
func (s *AIConfigService) TestModel(ctx context.Context, in AIModelInput) (model.AIModelConfig, error) {
	c, e := s.store.Load(ctx)
	if e != nil {
		return model.AIModelConfig{}, e
	}
	m, e := mergeAIModel(in, c.Models)
	if e == nil && m.APIKey == "" {
		e = response.ErrBadRequest("请配置 API Key")
	}
	return m, e
}
