package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/logbuf"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
)

// GetSystemLogs returns in-memory system log entries newer than the given
// sequence, backing the admin terminal-style log page.
// GET /api/admin/logs/system?after=0&limit=200
func GetSystemLogs(c *gin.Context) {
	after, _ := strconv.ParseInt(c.DefaultQuery("after", "0"), 10, 64)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	entries, latest := logbuf.Default.Since(after, limit)
	response.Success(c, gin.H{"entries": entries, "latest": latest})
}
