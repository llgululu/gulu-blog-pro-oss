package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

// AccessLogChan is a buffered channel for async access log writes.
var AccessLogChan = make(chan model.AccessLog, 1000)

// Stats records access logs for API requests.
func Stats() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)

		requestURL, referer := c.Request.URL.String(), c.Request.Referer()
		if isAIRequestPath(c.Request.URL.Path) {
			requestURL = c.Request.URL.Path
			referer = ""
		}
		log := model.AccessLog{
			ID:             primitive.NewObjectID(),
			IP:             c.ClientIP(),
			URL:            requestURL,
			Method:         c.Request.Method,
			UA:             c.Request.UserAgent(),
			Referer:        referer,
			ResponseTimeMs: duration.Milliseconds(),
			CreatedAt:      start,
		}

		select {
		case AccessLogChan <- log:
		default:
			// Channel full, drop the log
		}
	}
}
