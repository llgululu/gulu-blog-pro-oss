package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"github.com/redis/go-redis/v9"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
)

// HealthHandler provides endpoints for checking system health.
type HealthHandler struct {
	DB  *mongo.Database
	RDB *redis.Client
}

// NewHealthHandler creates a new HealthHandler with the given dependencies.
func NewHealthHandler(db *mongo.Database, rdb *redis.Client) *HealthHandler {
	return &HealthHandler{
		DB:  db,
		RDB: rdb,
	}
}

// HealthCheck handles GET /api/health.
// It verifies connectivity to both MongoDB and Redis and returns their status.
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	status := gin.H{
		"status": "ok",
		"mongo":  "ok",
		"redis":  "ok",
	}

	// Check MongoDB connectivity.
	if err := h.DB.Client().Ping(c.Request.Context(), nil); err != nil {
		status["mongo"] = "error"
		status["status"] = "degraded"
	}

	// Check Redis connectivity.
	if err := h.RDB.Ping(c.Request.Context()).Err(); err != nil {
		status["redis"] = "error"
		status["status"] = "degraded"
	}

	httpStatus := http.StatusOK
	if status["status"] != "ok" {
		httpStatus = http.StatusServiceUnavailable
	}

	c.JSON(httpStatus, response.Response{
		Code:    0,
		Message: "success",
		Data:    status,
	})
}
