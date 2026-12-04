package model

const AIConfigCollection = "ai_config"

type AIModelConfig struct {
	ID              string `bson:"id" json:"id"`
	Name            string `bson:"name" json:"name"`
	Protocol        string `bson:"protocol" json:"protocol"`
	BaseURL         string `bson:"base_url" json:"base_url"`
	Model           string `bson:"model" json:"model"`
	APIKey          string `bson:"api_key" json:"-"`
	Enabled         bool   `bson:"enabled" json:"enabled"`
	MaxOutputTokens int    `bson:"max_output_tokens" json:"max_output_tokens"`
}
type AIConfig struct {
	Revision       int64           `bson:"revision" json:"revision"`
	Enabled        bool            `bson:"enabled" json:"enabled"`
	DefaultModelID string          `bson:"default_model_id" json:"default_model_id"`
	Models         []AIModelConfig `bson:"models" json:"-"`
}

// Zero is the legacy configuration; keep its effective output budget unchanged.
func (m AIModelConfig) OutputTokenLimit() int {
	if m.MaxOutputTokens == 0 {
		return 8192
	}
	return m.MaxOutputTokens
}
