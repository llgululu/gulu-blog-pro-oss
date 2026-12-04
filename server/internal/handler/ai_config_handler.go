package handler

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/aiprovider"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
	"io"
	"net/http"
)

type AIConfigHandler struct {
	config  *service.AIConfigService
	client  *aiprovider.Client
	writing *service.AIWritingService
}

func NewAIConfigHandler(c *service.AIConfigService, p *aiprovider.Client, w *service.AIWritingService) *AIConfigHandler {
	return &AIConfigHandler{c, p, w}
}
func decodeAI(c *gin.Context, v interface{}) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return response.ErrBadRequest("请求参数无效或超过长度限制")
	}
	if e := d.Decode(new(interface{})); e != io.EOF {
		return response.ErrBadRequest("请求必须为单个 JSON 对象")
	}
	return nil
}
func (h *AIConfigHandler) Get(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	v, e := h.config.Get(c.Request.Context())
	if e != nil {
		response.HandleAppError(c, e)
		return
	}
	response.Success(c, v)
}
func (h *AIConfigHandler) Update(c *gin.Context) {
	var in service.AIConfigInput
	if e := decodeAI(c, &in); e != nil {
		response.HandleAppError(c, e)
		return
	}
	v, e := h.config.Update(c.Request.Context(), in)
	if e != nil {
		response.HandleAppError(c, e)
		return
	}
	if !v.Enabled {
		h.writing.CancelActive()
	}
	response.Success(c, v)
}
func (h *AIConfigHandler) Models(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	v, e := h.config.Models(c.Request.Context())
	if e != nil {
		response.HandleAppError(c, e)
		return
	}
	response.Success(c, v)
}
func (h *AIConfigHandler) Test(c *gin.Context) {
	var in service.AIModelInput
	if e := decodeAI(c, &in); e != nil {
		response.HandleAppError(c, e)
		return
	}
	m, e := h.config.TestModel(c.Request.Context(), in)
	if e == nil {
		e = h.client.Test(c.Request.Context(), m)
	}
	if e != nil {
		response.HandleAppError(c, response.ErrBadRequest(e.Error()))
		return
	}
	response.SuccessWithMessage(c, "模型连接成功", nil)
}
