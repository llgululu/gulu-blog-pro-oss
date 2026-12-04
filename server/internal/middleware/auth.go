package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/jwt"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
)

// Auth returns a middleware that validates JWT access tokens from cookies.
func Auth(cfg *config.Config, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("access_token")
		if err != nil || accessToken == "" {
			response.Error(c, http.StatusUnauthorized, response.ErrCodeUnauthorized, "未登录")
			c.Abort()
			return
		}

		// Check blacklist
		hashed := hashToken(accessToken)
		exists, err := rdb.Exists(c.Request.Context(), "blacklist:"+hashed).Result()
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, response.ErrCodeInternal, "登录状态校验暂时不可用，请稍后重试")
			c.Abort()
			return
		}
		if exists > 0 {
			response.Error(c, http.StatusUnauthorized, response.ErrCodeTokenBlacklisted, "令牌已失效")
			c.Abort()
			return
		}

		// Parse token
		claims, err := jwt.ParseToken(accessToken, cfg.JWTSecret, "access")
		if err != nil {
			if strings.Contains(err.Error(), "token is expired") {
				response.Error(c, http.StatusUnauthorized, response.ErrCodeTokenExpired, "访问令牌已过期")
			} else {
				response.Error(c, http.StatusUnauthorized, response.ErrCodeTokenInvalid, "无效的访问令牌")
			}
			c.Abort()
			return
		}

		// Inject user ID into context
		c.Set("userID", claims.UserID)
		c.Next()
	}
}

func hashToken(token string) string {
	h := sha256.New()
	h.Write([]byte(token))
	return hex.EncodeToString(h.Sum(nil))
}
