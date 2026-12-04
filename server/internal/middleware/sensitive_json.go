package middleware

import (
	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"mime"
	"net/http"
	"strings"
)

// SensitiveJSON prevents browser form submissions from reaching credential
// management and generation endpoints. Non-browser clients still require auth.
func SensitiveJSON(allowedOrigins string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, origin := range strings.Split(allowedOrigins, ",") {
		if origin = strings.TrimSpace(origin); origin != "" && origin != "*" {
			allowed[origin] = true
		}
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		sameOrigin := origin == "http://"+c.Request.Host || origin == "https://"+c.Request.Host
		if origin == "null" || (origin != "" && !sameOrigin && !allowed[origin]) || (origin == "" && c.GetHeader("Sec-Fetch-Site") == "cross-site") {
			response.HandleAppError(c, response.ErrForbidden("请求来源不受信任"))
			c.Abort()
			return
		}
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			response.HandleAppError(c, response.ErrBadRequest("此接口仅接受 application/json 请求"))
			c.Abort()
			return
		}
		c.Next()
	}
}
