package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthCookiesFollowHTTPSAndProxyTermination(t *testing.T) {
	for _, tc := range []struct {
		name string
		url string
		forwardedProto string
		secure bool
	}{
		{"direct-http", "http://example.invalid/api/auth/login", "", false},
		{"direct-https", "https://example.invalid/api/auth/login", "", true},
		{"nginx-https", "http://example.invalid/api/auth/login", "https", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, tc.url, nil)
			ctx.Request.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
			handler := &AuthHandler{}
			handler.setTokenCookie(ctx, "access_token", "test-only-token", 60)
			cookies := recorder.Result().Cookies()
			if len(cookies) != 1 { t.Fatal("cookie missing") }
			cookie := cookies[0]
			if cookie.Secure != tc.secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/api" {
				t.Fatal("incorrect authentication cookie flags")
			}
		})
	}
}
