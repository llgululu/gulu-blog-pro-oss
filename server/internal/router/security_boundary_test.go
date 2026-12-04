package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/testutil"
)

func TestEveryAdminRouteRejectsAnonymousRequests(t *testing.T) {
	_, db := testutil.Mongo(t)
	engine := SetupRouter(&config.Config{
		GinMode: gin.TestMode,
		UploadDir: t.TempDir(),
		CORSAllowedOrigins: "http://localhost",
		JWTSecret: "test-only-signing-key",
	}, db, nil)
	checked := 0
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/admin/") && route.Path != "/api/auth/logout" {
			continue
		}
		path := strings.NewReplacer(":articleID", "507f1f77bcf86cd799439012", ":id", "507f1f77bcf86cd799439011").Replace(route.Path)
		t.Run(route.Method+" "+path, func(t *testing.T) {
			request := httptest.NewRequest(route.Method, path, nil)
			request.Header.Set("Authorization", "ArticlePassword test-only-article-password")
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("anonymous request was not rejected: %d", recorder.Code)
			}
			if recorder.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("API response lacks no-store")
			}
		})
		checked++
	}
	if checked == 0 { t.Fatal("no protected routes checked") }
}
