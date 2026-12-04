package handler

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func SPAFallback(staticDir string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Skip API routes
		if strings.HasPrefix(path, "/api/") {
			c.Next()
			return
		}

		// Try to serve static file
		filePath := staticDir + path
		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			c.File(filePath)
			return
		}

		// Fallback to index.html for SPA routing
		c.File(staticDir + "/index.html")
	}
}
