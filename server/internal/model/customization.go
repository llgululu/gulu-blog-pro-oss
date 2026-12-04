package model

const (
	CustomizationConfigKey    = "customization"
	CustomizationCodeMaxBytes = 128 * 1024
)

// CustomizationConfig is stored as one JSON string in site_config.
type CustomizationConfig struct {
	Enabled bool   `json:"enabled"`
	HTML    string `json:"html"`
	CSS     string `json:"css"`
	JS      string `json:"js"`
}
