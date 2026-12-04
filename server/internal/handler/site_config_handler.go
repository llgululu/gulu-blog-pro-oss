package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type SiteConfigHandler struct {
	configService *service.SiteConfigService
}

func NewSiteConfigHandler(configService *service.SiteConfigService) *SiteConfigHandler {
	return &SiteConfigHandler{configService: configService}
}

// GET /api/site-config
func (h *SiteConfigHandler) GetPublic(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	configs, err := h.configService.GetPublic(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, configs)
}

// GET /api/admin/site-config
func (h *SiteConfigHandler) AdminGet(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	configs, err := h.configService.GetAll(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, configs)
}

// PUT /api/admin/site-config
func (h *SiteConfigHandler) AdminUpdate(c *gin.Context) {
	var configs map[string]string
	if err := c.ShouldBindJSON(&configs); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}
	if err := h.configService.Update(c.Request.Context(), configs); err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessWithMessage(c, "配置更新成功", nil)
}
