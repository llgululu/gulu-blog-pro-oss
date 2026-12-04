package handler

import (
	"github.com/gin-gonic/gin"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type LogHandler struct {
	logService *service.LogService
}

func NewLogHandler(logService *service.LogService) *LogHandler {
	return &LogHandler{logService: logService}
}

// GET /api/admin/logs/login
func (h *LogHandler) AdminLoginLogs(c *gin.Context) {
	params := response.GetPaginationParams(c)

	logs, total, err := h.logService.ListLoginLogs(c.Request.Context(), params.Page, params.PageSize)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	if logs == nil {
		logs = []model.LoginLog{}
	}
	response.SuccessPaginated(c, logs, total, params)
}

// DELETE /api/admin/logs/login
func (h *LogHandler) AdminClearLoginLogs(c *gin.Context) {
	if err := h.logService.ClearLoginLogs(c.Request.Context()); err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, nil)
}
