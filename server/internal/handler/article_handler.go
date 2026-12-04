package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/baidupush"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type ArticleHandler struct {
	articleService *service.ArticleService
	eventBus       *service.EventBus
	configRepo     *repository.SiteConfigRepository
}

func NewArticleHandler(articleService *service.ArticleService, eventBus *service.EventBus, configRepo *repository.SiteConfigRepository) *ArticleHandler {
	return &ArticleHandler{articleService: articleService, eventBus: eventBus, configRepo: configRepo}
}

// GET /api/articles
func (h *ArticleHandler) List(c *gin.Context) {
	params := response.GetPaginationParams(c)
	list, total, err := h.articleService.ListPublished(c.Request.Context(),
		params.Page, params.PageSize,
		c.Query("category"), c.Query("tag"), c.Query("keyword"),
		c.DefaultQuery("sort", "newest"))
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, list, total, params)
}

// GET /api/articles/:slug
func (h *ArticleHandler) GetBySlug(c *gin.Context) {
	article, err := h.articleService.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, article)
}

// POST /api/articles/:slug/like
func (h *ArticleHandler) Like(c *gin.Context) {
	slug := c.Param("slug")
	var req struct {
		Fingerprint string `json:"fingerprint"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		// Fingerprint is optional, continue without it.
		req.Fingerprint = ""
	}

	liked, likeCount, err := h.articleService.Like(c.Request.Context(), slug, req.Fingerprint)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	msg := "点赞成功"
	if !liked {
		msg = "已取消点赞"
	}
	response.SuccessWithMessage(c, msg, gin.H{"liked": liked, "like_count": likeCount})
}

// POST /api/articles/:slug/verify
func (h *ArticleHandler) VerifyPassword(c *gin.Context) {
	slug := c.Param("slug")
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请输入密码")
		return
	}
	resp, err := h.articleService.VerifyPassword(c.Request.Context(), slug, req.Password)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, resp)
}

// GET /api/admin/articles
func (h *ArticleHandler) AdminList(c *gin.Context) {
	params := response.GetPaginationParams(c)
	categoryID, tagID := c.Query("category"), c.Query("tag")
	for _, value := range []string{categoryID, tagID} {
		if value != "" {
			if _, err := primitive.ObjectIDFromHex(value); err != nil {
				response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "分类或标签 ID 无效")
				return
			}
		}
	}
	list, total, err := h.articleService.ListAll(c.Request.Context(),
		params.Page, params.PageSize, c.Query("status"), c.Query("keyword"), categoryID, tagID)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, list, total, params)
}

// GET /api/admin/articles/:id
func (h *ArticleHandler) AdminGet(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}
	resp := h.articleService.GetAdminDetail(c.Request.Context(), id)
	if resp == nil {
		response.Error(c, http.StatusNotFound, response.ErrCodeNotFound, "文章不存在")
		return
	}
	response.Success(c, resp)
}

// POST /api/admin/articles
func (h *ArticleHandler) AdminCreate(c *gin.Context) {
	var req model.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	reqMap := reqToMap(req)
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "article.create.before",
		Data: reqMap,
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}
	if modified != nil {
		if err := mapToReq(modified, &req); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的文章数据无效"))
			return
		}
	}

	article, err := h.articleService.Create(c.Request.Context(), &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "article.create.after",
		Data: structToMap(article),
	})
	if article.Status == "published" {
		baidupush.PushAsync(h.configRepo, article.Slug)
	}

	response.Success(c, article)
}

// PUT /api/admin/articles/:id
func (h *ArticleHandler) AdminUpdate(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}
	var req model.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	reqMap := reqToMap(req)
	reqMap["id"] = id.Hex()
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "article.update.before",
		Data: reqMap,
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}
	if modified != nil {
		delete(modified, "id")
		if err := mapToReq(modified, &req); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的文章数据无效"))
			return
		}
	}

	article, err := h.articleService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "article.update.after",
		Data: structToMap(article),
	})
	if article.Status == "published" {
		baidupush.PushAsync(h.configRepo, article.Slug)
	}

	response.Success(c, article)
}

// DELETE /api/admin/articles/:id
func (h *ArticleHandler) AdminDelete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}

	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "article.delete.before",
		Data: map[string]interface{}{"id": id.Hex()},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if err := h.articleService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "article.delete.after",
		Data: map[string]interface{}{"id": id.Hex()},
	})

	response.SuccessWithMessage(c, "删除成功", nil)
}

// PUT /api/admin/articles/:id/status
func (h *ArticleHandler) AdminUpdateStatus(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}
	var req struct {
		Status    string `json:"status" binding:"required"`
		IsTop     *bool  `json:"is_top"`
		MoveToTop bool   `json:"move_to_top"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	previous := h.articleService.GetAdminDetail(c.Request.Context(), id)
	if previous == nil {
		response.HandleAppError(c, response.ErrNotFound("文章不存在"))
		return
	}
	before := map[string]interface{}{"id": id.Hex(), "status": req.Status, "is_top": previous.IsTop, "move_to_top": req.MoveToTop,
		"previous": map[string]interface{}{"status": previous.Status, "is_top": previous.IsTop}}
	if req.IsTop != nil {
		before["is_top"] = *req.IsTop
	}
	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "article.status.before",
		Data: before,
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if err := h.articleService.UpdateStatus(c.Request.Context(), id, req.Status, req.IsTop, req.MoveToTop); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "article.status.after",
		Data: before,
	})

	response.SuccessWithMessage(c, "状态更新成功", nil)
}

// PUT /api/admin/articles/:id/hidden
func (h *ArticleHandler) AdminToggleHidden(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}
	var req struct {
		Hidden bool `json:"hidden"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	if err := h.articleService.ToggleHidden(c.Request.Context(), id, req.Hidden); err != nil {
		response.HandleAppError(c, err)
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Helper: convert struct to map via JSON marshal/unmarshal
func reqToMap(v interface{}) map[string]interface{} {
	data, err := json.Marshal(v)
	if err != nil {
		return map[string]interface{}{}
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return map[string]interface{}{}
	}
	return m
}

func mapToReq(m map[string]interface{}, target interface{}) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return err
	}
	return binding.Validator.ValidateStruct(target)
}

func structToMap(v interface{}) map[string]interface{} {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil
	}
	return m
}
