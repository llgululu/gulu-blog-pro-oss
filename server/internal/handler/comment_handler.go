package handler

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type CommentHandler struct {
	commentService *service.CommentService
	eventBus       *service.EventBus
}

func NewCommentHandler(commentService *service.CommentService, eventBus *service.EventBus) *CommentHandler {
	return &CommentHandler{commentService: commentService, eventBus: eventBus}
}

// Passwords travel only in a header, never in a URL or public response.
// Percent encoding supports Unicode passwords within HTTP header constraints.
func commentArticlePassword(c *gin.Context) (string, error) {
	header := c.GetHeader("Authorization")
	if header == "" {
		return "", nil
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "ArticlePassword") {
		// Other authorization schemes do not grant article-password access.
		return "", nil
	}
	password, err := url.PathUnescape(parts[1])
	if err != nil {
		return "", response.ErrBadRequest("文章密码格式错误")
	}
	return password, nil
}

// GET /api/comments?article_id=xxx
func (h *CommentHandler) GetByArticle(c *gin.Context) {
	articleID, err := primitive.ObjectIDFromHex(c.Query("article_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}
	password, err := commentArticlePassword(c)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	comments, err := h.commentService.GetByArticle(c.Request.Context(), articleID, password)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, map[string]interface{}{
		"list":      comments,
		"total":     len(comments),
		"page":      1,
		"page_size": len(comments),
	})
}

// POST /api/comments
func (h *CommentHandler) Create(c *gin.Context) {
	var req struct {
		ArticleID string `json:"article_id" binding:"required"`
		model.CreateCommentRequest
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}
	articleID, err := primitive.ObjectIDFromHex(req.ArticleID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的文章ID")
		return
	}

	password, err := commentArticlePassword(c)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	// Reject unauthorized article access before running public-triggered hooks.
	if err := h.commentService.CheckArticleAccess(c.Request.Context(), articleID, password); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// Before hook
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "comment.create.before",
		Data: map[string]interface{}{"article_id": req.ArticleID, "content": req.Content, "nickname": req.Nickname},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if modified != nil {
		fields := map[string]interface{}{}
		for _, key := range []string{"content", "nickname"} {
			if value, ok := modified[key]; ok {
				fields[key] = value
			}
		}
		if err := mapToReq(fields, &req.CreateCommentRequest); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的评论数据无效"))
			return
		}
	}

	comment, err := h.commentService.Create(c.Request.Context(), articleID, &req.CreateCommentRequest, password)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "comment.create.after",
		Data: structToMap(comment),
	})

	response.Success(c, gin.H{"id": comment.ID.Hex()})
}

// GET /api/admin/comments
func (h *CommentHandler) AdminList(c *gin.Context) {
	params := response.GetPaginationParams(c)
	comments, total, err := h.commentService.ListAll(c.Request.Context(),
		params.Page, params.PageSize, c.Query("status"))
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, comments, total, params)
}

// PUT /api/admin/comments/:id/status
func (h *CommentHandler) AdminUpdateStatus(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的评论ID")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "comment.approval.before",
		Data: map[string]interface{}{"id": id.Hex(), "status": req.Status},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if modified != nil {
		if err := mapToReq(modified, &req); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的评论数据无效"))
			return
		}
	}

	if err := h.commentService.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "comment.approval.after",
		Data: map[string]interface{}{"id": id.Hex(), "status": req.Status},
	})

	response.SuccessWithMessage(c, "状态更新成功", nil)
}

// POST /api/admin/comments/:id/reply
func (h *CommentHandler) AdminReply(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的评论ID")
		return
	}
	var req struct {
		Reply string `json:"reply" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}

	// Before hook
	modified, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "comment.reply.before",
		Data: map[string]interface{}{"id": id.Hex(), "reply": req.Reply},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if modified != nil {
		if err := mapToReq(modified, &req); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的评论数据无效"))
			return
		}
	}

	if err := h.commentService.Reply(c.Request.Context(), id, req.Reply); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "comment.reply.after",
		Data: map[string]interface{}{"id": id.Hex(), "reply": req.Reply},
	})

	response.SuccessWithMessage(c, "回复成功", nil)
}

// DELETE /api/admin/comments/:id
func (h *CommentHandler) AdminDelete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的评论ID")
		return
	}

	// Before hook
	_, abort, _ := h.eventBus.EmitBefore(c.Request.Context(), service.Event{
		Name: "comment.delete.before",
		Data: map[string]interface{}{"id": id.Hex()},
	})
	if abort {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "操作被流水线拦截")
		return
	}

	if err := h.commentService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}

	// After hook (async)
	h.eventBus.Emit(c.Request.Context(), service.Event{
		Name: "comment.delete.after",
		Data: map[string]interface{}{"id": id.Hex()},
	})

	response.SuccessWithMessage(c, "删除成功", nil)
}
