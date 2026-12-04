package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// MongoDB
	MongoURI    string
	MongoDBName string

	// Redis
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// JWT
	JWTSecret         string
	JWTRefreshSecret  string
	JWTAccessExpiry   time.Duration
	JWTRefreshExpiry  time.Duration

	// Server
	ServerPort string
	ServerHost string
	TrustedProxies []string
	AdminOrigin string

	// Admin seed account
	AdminUsername string
	AdminPassword string

	// CORS
	CORSAllowedOrigins string

	// Uploads
	UploadDir string

	// AI private gateway hosts (exact hostnames, no URLs).
	AIAllowedPrivateHosts []string

	// Gin mode
	GinMode string
}

// Load reads configuration from environment variables and applies defaults
// where values are not set.
func Load() (*Config, error) {
	cfg := &Config{
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017/gulu_blog"),
		MongoDBName: getEnv("MONGO_DB_NAME", "gulu_blog"),

		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		JWTSecret:        getEnv("JWT_SECRET", ""),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", ""),

		JWTAccessExpiry:  getEnvDuration("JWT_ACCESS_EXPIRY", 15*time.Minute),
		JWTRefreshExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", 168*time.Hour),

		ServerPort: getEnv("SERVER_PORT", "8000"),
		ServerHost: getEnv("SERVER_HOST", "127.0.0.1"),
		TrustedProxies: splitList(getEnv("TRUSTED_PROXIES", "127.0.0.1,::1")),
		AdminOrigin: strings.TrimRight(getEnv("ADMIN_ORIGIN", ""), "/"),

		AdminUsername: getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword: getEnv("ADMIN_PASSWORD", ""),

		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173"),

		UploadDir: getEnv("UPLOAD_DIR", "./uploads"),

		GinMode: getEnv("GIN_MODE", "debug"),
		AIAllowedPrivateHosts: splitList(getEnv("AI_ALLOWED_PRIVATE_HOSTS", "")),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validate checks that required configuration values are present.
func (c *Config) validate() error {
	if c.MongoURI == "" {
		return fmt.Errorf("MONGO_URI is required")
	}
	if c.MongoDBName == "" {
		return fmt.Errorf("MONGO_DB_NAME is required")
	}
	for name, secret := range map[string]string{"JWT_SECRET": c.JWTSecret, "JWT_REFRESH_SECRET": c.JWTRefreshSecret} {
		if len(secret) < 32 || strings.Contains(strings.ToLower(secret), "change-me") || strings.TrimSpace(secret) != secret {
			return fmt.Errorf("%s must be a random secret of at least 32 bytes, not an example value", name)
		}
		unique := map[rune]bool{}; for _, ch := range secret { unique[ch] = true }
		if len(unique) < 8 { return fmt.Errorf("%s has insufficient character diversity", name) }
	}
	if c.JWTSecret == c.JWTRefreshSecret { return fmt.Errorf("JWT secrets must be different") }
	if c.JWTAccessExpiry <= 0 || c.JWTAccessExpiry > time.Hour || c.JWTRefreshExpiry <= c.JWTAccessExpiry || c.JWTRefreshExpiry > 30*24*time.Hour {
		return fmt.Errorf("JWT access lifetime must be 0–1h; refresh lifetime must be longer and at most 720h")
	}
	if len(c.AdminPassword) < 8 || len(c.AdminPassword) > 72 || strings.Contains(strings.ToLower(c.AdminPassword), "change-me") {
		return fmt.Errorf("ADMIN_PASSWORD must be 8–72 bytes and not an example password")
	}
	if net.ParseIP(c.ServerHost) == nil { return fmt.Errorf("SERVER_HOST must be an explicit IP address") }
	for _, value := range c.TrustedProxies {
		if net.ParseIP(value) != nil { continue }
		if _, _, err := net.ParseCIDR(value); err != nil { return fmt.Errorf("invalid TRUSTED_PROXIES entry") }
	}
	if c.AdminOrigin != "" {
		u, err := url.Parse(c.AdminOrigin)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("ADMIN_ORIGIN must be an HTTPS origin without a path")
		}
	}
	for _, origin := range splitList(c.CORSAllowedOrigins) {
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.Contains(origin, "*") {
			return fmt.Errorf("CORS_ALLOWED_ORIGINS must contain explicit HTTP(S) origins")
		}
	}
	return nil
}

// getEnv reads an environment variable or returns the provided default value.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getEnvInt reads an integer environment variable or returns the provided default value.
func getEnvInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvDuration reads a duration environment variable (e.g. "15m", "168h")
// or returns the provided default value.
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvBool reads a boolean environment variable ("true"/"1" for true)
// or returns the provided default value.
func getEnvBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	return strings.EqualFold(valueStr, "true") || valueStr == "1"
}

func splitList(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") { if item = strings.TrimSpace(item); item != "" { result = append(result, item) } }
	return result
}
