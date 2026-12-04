package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type NavMenuHandler struct {
	navMenuService *service.NavMenuService
	eventBus       *service.EventBus
}

func NewNavMenuHandler(navMenuService *service.NavMenuService, eventBus *service.EventBus) *NavMenuHandler {
	return &NavMenuHandler{navMenuService: navMenuService, eventBus: eventBus}
}

// GET /api/nav-menus
func (h *NavMenuHandler) PublicList(c *gin.Context) {
	tree, err := h.navMenuService.List(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	if tree == nil {
		tree = []model.NavMenuTreeItem{}
	}
	response.Success(c, tree)
}

// GET /api/admin/nav-menus
func (h *NavMenuHandler) AdminList(c *gin.Context) {
	tree, err := h.navMenuService.List(c.Request.Context())
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	if tree == nil {
		tree = []model.NavMenuTreeItem{}
	}
	response.Success(c, tree)
}

// POST /api/admin/nav-menus
func (h *NavMenuHandler) AdminCreate(c *gin.Context) {
	var req model.CreateNavMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "nav_menu.create.before",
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

	item, err := h.navMenuService.Create(c.Request.Context(), &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "nav_menu.create.after",
		Data: structToMap(item),
	})

	response.Success(c, item)
}

// PUT /api/admin/nav-menus/:id
func (h *NavMenuHandler) AdminUpdate(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的菜单ID")
		return
	}
	var req model.CreateNavMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	data := reqToMap(req)
	data["id"] = id.Hex()
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "nav_menu.update.before",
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

	item, err := h.navMenuService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "nav_menu.update.after",
		Data: structToMap(item),
	})

	response.Success(c, item)
}

// DELETE /api/admin/nav-menus/:id
func (h *NavMenuHandler) AdminDelete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的菜单ID")
		return
	}

	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "nav_menu.delete.before",
		Data: map[string]interface{}{"id": id.Hex()},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if err := h.navMenuService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}

	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "nav_menu.delete.after",
		Data: map[string]interface{}{"id": id.Hex()},
	})

	response.SuccessWithMessage(c, "删除成功", nil)
}

// PUT /api/admin/nav-menus/reorder
func (h *NavMenuHandler) AdminReorder(c *gin.Context) {
	var req model.ReorderNavMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	if err := h.navMenuService.Reorder(c.Request.Context(), &req); err != nil {
		response.HandleAppError(c, err)
		return
	}

	response.SuccessWithMessage(c, "排序已更新", nil)
}
