package jwt

import (
	"testing"
	"time"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	secret := "test-secret-key-123456"
	userID := "507f1f77bcf86cd799439011"
	expiry := 15 * time.Minute

	token, err := GenerateAccessToken(userID, secret, expiry)
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("Token should not be empty")
	}

	claims, err := ParseToken(token, secret)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("UserID mismatch: got %q, want %q", claims.UserID, userID)
	}
	if claims.Issuer != "gulu-blog-pro" {
		t.Errorf("Issuer mismatch: got %q, want %q", claims.Issuer, "gulu-blog-pro")
	}
}

func TestGenerateAndParseRefreshToken(t *testing.T) {
	secret := "refresh-secret-key-654321"
	userID := "507f1f77bcf86cd799439022"
	expiry := 7 * 24 * time.Hour

	token, err := GenerateRefreshToken(userID, secret, expiry)
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}

	claims, err := ParseToken(token, secret)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("UserID mismatch: got %q, want %q", claims.UserID, userID)
	}
}

func TestParseTokenWithWrongSecret(t *testing.T) {
	token, _ := GenerateAccessToken("user123", "correct-secret", 15*time.Minute)

	_, err := ParseToken(token, "wrong-secret")
	if err == nil {
		t.Fatal("Expected error when parsing with wrong secret, got nil")
	}
}

func TestParseExpiredToken(t *testing.T) {
	// Generate a token that's already expired
	token, _ := GenerateAccessToken("user123", "secret", -1*time.Minute)

	_, err := ParseToken(token, "secret")
	if err == nil {
		t.Fatal("Expected error when parsing expired token, got nil")
	}
}

func TestParseInvalidToken(t *testing.T) {
	_, err := ParseToken("not-a-valid-token", "secret")
	if err == nil {
		t.Fatal("Expected error when parsing invalid token, got nil")
	}
}

func TestDifferentSecretsForAccessAndRefresh(t *testing.T) {
	accessSecret := "access-secret"
	refreshSecret := "refresh-secret"
	userID := "user123"

	accessToken, _ := GenerateAccessToken(userID, accessSecret, 15*time.Minute)
	refreshToken, _ := GenerateRefreshToken(userID, refreshSecret, 7*24*time.Hour)

	// Access token should fail with refresh secret
	_, err := ParseToken(accessToken, refreshSecret)
	if err == nil {
		t.Fatal("Access token should not parse with refresh secret")
	}

	// Refresh token should fail with access secret
	_, err = ParseToken(refreshToken, accessSecret)
	if err == nil {
		t.Fatal("Refresh token should not parse with access secret")
	}

	// Both should work with their own secrets
	_, err = ParseToken(accessToken, accessSecret)
	if err != nil {
		t.Fatalf("Access token should parse with access secret: %v", err)
	}
	_, err = ParseToken(refreshToken, refreshSecret)
	if err != nil {
		t.Fatalf("Refresh token should parse with refresh secret: %v", err)
	}
}
