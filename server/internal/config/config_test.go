package config

import (
	"strings"
	"testing"
	"time"
)

// validConfig returns a Config that passes every validation rule except the
// one under test, so a single field can be varied in isolation.
func validConfig() *Config {
	return &Config{
		MongoURI:    "mongodb://localhost:27017/gulu_blog",
		MongoDBName: "gulu_blog",

		JWTSecret:        "0123456789abcdef0123456789abcdef",
		JWTRefreshSecret: "fedcba9876543210fedcba9876543210",

		JWTAccessExpiry:  15 * time.Minute,
		JWTRefreshExpiry: 168 * time.Hour,

		ServerPort:     "8000",
		ServerHost:     "127.0.0.1",
		TrustedProxies: []string{"127.0.0.1"},

		AdminUsername: "admin",
		AdminPassword: "valid-admin-password",

		CORSAllowedOrigins: "http://localhost:5173",

		UploadDir: "./uploads",
		GinMode:   "debug",
	}
}

func TestValidateAdminPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"8 bytes is accepted", strings.Repeat("a", 8), false},
		{"10 bytes is accepted", strings.Repeat("a", 10), false},
		{"7 bytes is rejected", strings.Repeat("a", 7), true},
		{"72 bytes is accepted", strings.Repeat("a", 72), false},
		{"73 bytes is rejected", strings.Repeat("a", 73), true},
		{"example password is rejected", "change-me-password", true},
		{"empty is rejected", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.AdminPassword = tt.password
			err := cfg.validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate() with ADMIN_PASSWORD %q: error = %v, wantErr = %v", tt.password, err, tt.wantErr)
			}
		})
	}
}
