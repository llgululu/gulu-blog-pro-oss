package middleware

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
)

// Increment and expiry must be atomic: separate INCR/EXPIRE calls can leave a
// permanent counter after a failure. Blocked requests do not extend the window.
// Return zero when allowed, otherwise the remaining wait in milliseconds.
var rateLimitScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 then
    redis.call('PEXPIRE', KEYS[1], ARGV[2])
    ttl = tonumber(ARGV[2])
end
if count > tonumber(ARGV[1]) then
    return math.max(1, ttl)
end
return 0
`)

// RateLimit uses a fixed bucket per scope and client IP across app instances.
// Scopes are server-defined, never a raw URL, slug or other attacker input.
func RateLimit(rdb *redis.Client, scope string, limit int, window time.Duration) gin.HandlerFunc {
	if scope == "" || limit < 1 || window < time.Millisecond {
		panic("invalid rate limit policy")
	}
	return func(c *gin.Context) {
		unavailable := func() {
			c.Header("Retry-After", "5")
			response.Error(c, http.StatusServiceUnavailable, response.ErrCodeInternal, "请求频率校验暂时不可用，请稍后重试")
			c.Abort()
		}
		if rdb == nil {
			unavailable()
			return
		}
		ip := c.ClientIP()
		if parsed := net.ParseIP(ip); parsed != nil {
			ip = parsed.String()
		}
		key := "ratelimit:v2:" + scope + ":" + ip
		wait, err := rateLimitScript.Run(c.Request.Context(), rdb, []string{key}, limit, window.Milliseconds()).Int64()
		if err != nil {
			// Never bypass brute-force protection when Redis is unavailable.
			unavailable()
			return
		}
		if wait > 0 {
			c.Header("Retry-After", strconv.FormatInt((wait+999)/1000, 10))
			response.Error(c, http.StatusTooManyRequests, 42900, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
