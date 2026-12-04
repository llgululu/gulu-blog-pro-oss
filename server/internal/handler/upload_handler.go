package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type UploadHandler struct {
	uploadDir    string
	mediaService *service.MediaService
	eventBus     *service.EventBus
}

func NewUploadHandler(uploadDir string, mediaService *service.MediaService, eventBus *service.EventBus) *UploadHandler {
	return &UploadHandler{uploadDir: uploadDir, mediaService: mediaService, eventBus: eventBus}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	policy, err := h.mediaService.UploadPolicy(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	// The persisted policy bounds parsing as well as file validation.
	limit := policy.RequestLimit()
	if c.Request.ContentLength > limit {
		response.Error(c, http.StatusRequestEntityTooLarge, response.ErrCodeBadRequest, "上传请求过大，请检查上传限制")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			response.Error(c, http.StatusRequestEntityTooLarge, response.ErrCodeBadRequest, "上传请求过大，请检查上传限制")
			return
		}
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请选择文件")
		return
	}
	defer file.Close()

	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "media.upload.before",
		Data: map[string]interface{}{"filename": header.Filename, "size": header.Size},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	media, err := h.mediaService.Upload(c.Request.Context(), file, header)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "media.upload.after",
		Data: map[string]interface{}{
			"id":            media.ID.Hex(),
			"url":           media.URL,
			"original_name": media.OriginalName,
			"size":          media.Size,
		},
	})

	response.Success(c, gin.H{
		"url":           media.URL,
		"original_name": media.OriginalName,
		"size":          media.Size,
		"format":        media.Format,
		"width":         media.Width,
		"height":        media.Height,
	})
}

// GET /api/admin/media
func (h *UploadHandler) List(c *gin.Context) {
	params := response.GetPaginationParams(c)
	list, total, err := h.mediaService.ListPaged(c.Request.Context(),
		params.Page, params.PageSize, c.Query("keyword"))
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, list, total, params)
}

// DELETE /api/admin/media/:id
func (h *UploadHandler) Delete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的媒体ID")
		return
	}

	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "media.delete.before",
		Data: map[string]interface{}{"id": id.Hex()},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if err := h.mediaService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "media.delete.after",
		Data: map[string]interface{}{"id": id.Hex()},
	})

	response.SuccessWithMessage(c, "删除成功", nil)
}

// Policy exposes only upload rules, never storage credentials.
func (h *UploadHandler) Policy(c *gin.Context) {
	policy, err := h.mediaService.UploadPolicy(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, policy)
}
