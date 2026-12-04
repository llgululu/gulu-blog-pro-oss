package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type TagHandler struct {
	tagService *service.TagService
	eventBus   *service.EventBus
}

func NewTagHandler(tagService *service.TagService, eventBus *service.EventBus) *TagHandler {
	return &TagHandler{tagService: tagService, eventBus: eventBus}
}

// GET /api/tags
func (h *TagHandler) List(c *gin.Context) {
	// Keep the array response for existing selectors; catalog/search callers
	// explicitly request a bounded page.
	if c.Query("page") != "" || c.Query("page_size") != "" || c.Query("keyword") != "" {
		params := response.GetPaginationParams(c)
		list, total, err := h.tagService.ListPublicPaged(c.Request.Context(),
			params.Page, params.PageSize, c.Query("keyword"))
		if err != nil {
			response.HandleAppError(c, err)
			return
		}
		response.SuccessPaginated(c, list, total, params)
		return
	}
	list, err := h.tagService.List(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, list)
}

// GET /api/admin/tags
func (h *TagHandler) AdminList(c *gin.Context) {
	params := response.GetPaginationParams(c)
	list, total, err := h.tagService.ListPaged(c.Request.Context(),
		params.Page, params.PageSize, c.Query("keyword"))
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, list, total, params)
}

// POST /api/admin/tags
func (h *TagHandler) AdminCreate(c *gin.Context) {
	var req model.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "tag.create.before",
		Data: reqToMap(req),
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if modified != nil {
		if err := mapToReq(modified, &req); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的数据无效"))
			return
		}
	}

	tag, err := h.tagService.Create(c.Request.Context(), &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "tag.create.after",
		Data: structToMap(tag),
	})

	response.Success(c, tag)
}

// PUT /api/admin/tags/:id
func (h *TagHandler) AdminUpdate(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的标签ID")
		return
	}
	var req model.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	data := reqToMap(req)
	data["id"] = id.Hex()
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "tag.update.before",
		Data: data,
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if modified != nil {
		if err := mapToReq(modified, &req); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的数据无效"))
			return
		}
	}

	tag, err := h.tagService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "tag.update.after",
		Data: structToMap(tag),
	})

	response.Success(c, tag)
}

// DELETE /api/admin/tags/:id
func (h *TagHandler) AdminDelete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的标签ID")
		return
	}

	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "tag.delete.before",
		Data: map[string]interface{}{"id": id.Hex()},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if err := h.tagService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "tag.delete.after",
		Data: map[string]interface{}{"id": id.Hex()},
	})

	response.SuccessWithMessage(c, "删除成功", nil)
}
