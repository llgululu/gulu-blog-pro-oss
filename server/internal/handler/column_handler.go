package handler

import (
	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ColumnHandler struct {
	svc    *service.ColumnService
	events *service.EventBus
}

func NewColumnHandler(svc *service.ColumnService, events ...*service.EventBus) *ColumnHandler {
	bus := service.NewEventBus()
	if len(events) > 0 && events[0] != nil {
		bus = events[0]
	}
	return &ColumnHandler{svc: svc, events: bus}
}

func (h *ColumnHandler) before(c *gin.Context, name string, data map[string]interface{}, target interface{}) bool {
	modified, abort, err := h.events.EmitBefore(c.Request.Context(), service.Event{Name: name, Data: data})
	if err != nil {
		response.HandleAppError(c, response.ErrInternal("流水线执行失败"))
		return false
	}
	if abort {
		response.HandleAppError(c, response.ErrBadRequest("操作被流水线拦截"))
		return false
	}
	if target != nil && modified != nil {
		// IDs, directory membership and the optimistic-lock revision are immutable in hooks.
		for _, key := range []string{"id", "previous", "article_ids", "revision"} {
			delete(modified, key)
		}
		if err := mapToReq(modified, target); err != nil {
			response.HandleAppError(c, response.ErrBadRequest("流水线修改后的专栏数据无效"))
			return false
		}
	}
	return true
}
func (h *ColumnHandler) after(c *gin.Context, name string, data map[string]interface{}) {
	h.events.Emit(c.Request.Context(), service.Event{Name: name, Data: data})
}
func (h *ColumnHandler) snapshot(c *gin.Context, id primitive.ObjectID) (map[string]interface{}, bool) {
	data, err := h.svc.GetEventSnapshot(c.Request.Context(), id)
	if err != nil {
		response.HandleAppError(c, err)
		return nil, false
	}
	return data, true
}
func columnDirectoryChanged(previous map[string]interface{}, ids []string) bool {
	stored, _ := previous["article_ids"].([]interface{})
	if len(stored) != len(ids) {
		return true
	}
	for i, id := range ids {
		if stored[i] != id {
			return true
		}
	}
	return false
}

func columnReply(c *gin.Context, data interface{}, err error) {
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, data)
}
func columnID(c *gin.Context, key string) (primitive.ObjectID, bool) {
	id, err := primitive.ObjectIDFromHex(c.Param(key))
	if err != nil {
		response.HandleAppError(c, response.ErrBadRequest("无效的 ID"))
		return id, false
	}
	return id, true
}
func columnQuery(c *gin.Context) model.ColumnQuery {
	p := response.GetPaginationParams(c)
	return model.ColumnQuery{Page: p.Page, PageSize: p.PageSize, Keyword: c.Query("keyword"), Kind: c.Query("kind"), Status: c.Query("status")}
}
func columnPaging(c *gin.Context) (int64, int64) {
	p := response.GetPaginationParams(c)
	if c.Query("page_size") == "" {
		p.PageSize = 30
	}
	return p.Page, p.PageSize
}
func (h *ColumnHandler) List(c *gin.Context) {
	q := columnQuery(c)
	data, total, err := h.svc.ListPublic(c.Request.Context(), q)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, data, total, response.PaginationParams{Page: q.Page, PageSize: q.PageSize})
}
func (h *ColumnHandler) Get(c *gin.Context) {
	d, e := h.svc.GetPublic(c.Request.Context(), c.Param("slug"))
	columnReply(c, d, e)
}
func (h *ColumnHandler) Articles(c *gin.Context) {
	p, z := columnPaging(c)
	d, e := h.svc.GetPublicDirectory(c.Request.Context(), c.Param("slug"), p, z)
	columnReply(c, d, e)
}
func (h *ColumnHandler) Navigation(c *gin.Context) {
	id, ok := columnID(c, "articleID")
	if !ok {
		return
	}
	d, e := h.svc.GetNavigation(c.Request.Context(), c.Param("slug"), id)
	columnReply(c, d, e)
}
func (h *ColumnHandler) ArticleColumns(c *gin.Context) {
	d, e := h.svc.GetPublicArticleColumns(c.Request.Context(), c.Param("slug"))
	columnReply(c, d, e)
}
func (h *ColumnHandler) AdminList(c *gin.Context) {
	q := columnQuery(c)
	data, total, err := h.svc.ListAdmin(c.Request.Context(), q)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, data, total, response.PaginationParams{Page: q.Page, PageSize: q.PageSize})
}
func (h *ColumnHandler) AdminCreate(c *gin.Context) {
	var r model.CreateColumnRequest
	if e := c.ShouldBindJSON(&r); e != nil {
		response.HandleAppError(c, response.ErrBadRequest("请求参数错误"))
		return
	}
	if !h.before(c, "column.create.before", reqToMap(r), &r) {
		return
	}
	statusData := reqToMap(r)
	statusData["previous"] = map[string]interface{}{"status": ""}
	if r.Status == "published" && !h.before(c, "column.status.before", statusData, nil) {
		return
	}
	d, e := h.svc.Create(c.Request.Context(), &r)
	if e == nil {
		data := structToMap(d)
		data["article_ids"] = r.ArticleIDs
		h.after(c, "column.create.after", data)
		if d.Status == "published" {
			data["previous"] = map[string]interface{}{"status": ""}
			h.after(c, "column.status.after", data)
		}
	}
	columnReply(c, d, e)
}
func (h *ColumnHandler) AdminGet(c *gin.Context) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	d, e := h.svc.GetAdmin(c.Request.Context(), id)
	columnReply(c, d, e)
}
func (h *ColumnHandler) AdminUpdate(c *gin.Context) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	var r model.UpdateColumnRequest
	if e := c.ShouldBindJSON(&r); e != nil {
		response.HandleAppError(c, response.ErrBadRequest("请求参数错误"))
		return
	}
	previous, ok := h.snapshot(c, id)
	if !ok {
		return
	}
	data := reqToMap(r)
	data["id"] = id.Hex()
	data["previous"] = previous
	if !h.before(c, "column.update.before", data, &r) {
		return
	}
	statusChanged := r.Status != nil && *r.Status != previous["status"]
	directoryChanged := r.ArticleIDs != nil && columnDirectoryChanged(previous, *r.ArticleIDs)
	data = reqToMap(r)
	data["id"] = id.Hex()
	data["previous"] = previous
	if statusChanged && !h.before(c, "column.status.before", data, nil) {
		return
	}
	if directoryChanged {
		data["action"] = "replace"
		if !h.before(c, "column.directory.before", data, nil) {
			return
		}
	}
	d, e := h.svc.Update(c.Request.Context(), id, &r)
	if e == nil {
		result := structToMap(d)
		result["previous"] = previous
		result["move_to_top"] = r.MoveToTop
		if r.ArticleIDs != nil {
			result["article_ids"] = *r.ArticleIDs
		}
		h.after(c, "column.update.after", result)
		if statusChanged {
			h.after(c, "column.status.after", result)
		}
		if directoryChanged {
			result["action"] = "replace"
			h.after(c, "column.directory.after", result)
		}
	}
	columnReply(c, d, e)
}
func (h *ColumnHandler) AdminDelete(c *gin.Context) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	previous, ok := h.snapshot(c, id)
	if !ok {
		return
	}
	if !h.before(c, "column.delete.before", previous, nil) {
		return
	}
	err := h.svc.Delete(c.Request.Context(), id)
	if err == nil {
		h.after(c, "column.delete.after", previous)
	}
	columnReply(c, nil, err)
}
func (h *ColumnHandler) AdminArticles(c *gin.Context) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	p, z := columnPaging(c)
	d, e := h.svc.GetAdminDirectory(c.Request.Context(), id, p, z)
	columnReply(c, d, e)
}
func (h *ColumnHandler) AdminReplaceArticles(c *gin.Context) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	var r model.ReplaceColumnArticlesRequest
	if e := c.ShouldBindJSON(&r); e != nil {
		response.HandleAppError(c, response.ErrBadRequest("请求参数错误"))
		return
	}
	previous, ok := h.snapshot(c, id)
	if !ok {
		return
	}
	changed := r.ArticleIDs != nil && columnDirectoryChanged(previous, *r.ArticleIDs)
	data := reqToMap(r)
	data["id"] = id.Hex()
	data["previous"] = previous
	data["action"] = "replace"
	if changed && !h.before(c, "column.directory.before", data, nil) {
		return
	}
	d, e := h.svc.ReplaceDirectory(c.Request.Context(), id, &r)
	if e == nil && changed {
		result := structToMap(d)
		result["id"] = id.Hex()
		result["action"] = "replace"
		result["previous"] = previous
		h.after(c, "column.directory.after", result)
	}
	columnReply(c, d, e)
}
func (h *ColumnHandler) setMembership(c *gin.Context, include bool) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	article, ok := columnID(c, "articleID")
	if !ok {
		return
	}
	previous, ok := h.snapshot(c, id)
	if !ok {
		return
	}
	stored, _ := previous["article_ids"].([]interface{})
	present := false
	for _, storedID := range stored {
		if storedID == article.Hex() {
			present = true
			break
		}
	}
	changed := present != include
	action := "remove"
	if include {
		action = "add"
	}
	data := map[string]interface{}{"id": id.Hex(), "article_id": article.Hex(), "action": action, "previous": previous}
	if changed && !h.before(c, "column.directory.before", data, nil) {
		return
	}
	d, e := h.svc.SetMembership(c.Request.Context(), id, article, include)
	if e == nil && changed {
		result := structToMap(d)
		result["article_id"] = article.Hex()
		result["action"] = action
		result["previous"] = previous
		h.after(c, "column.directory.after", result)
	}
	columnReply(c, d, e)
}
func (h *ColumnHandler) AdminAddArticle(c *gin.Context)    { h.setMembership(c, true) }
func (h *ColumnHandler) AdminRemoveArticle(c *gin.Context) { h.setMembership(c, false) }
func (h *ColumnHandler) AdminArticleColumns(c *gin.Context) {
	id, ok := columnID(c, "id")
	if !ok {
		return
	}
	d, e := h.svc.GetAdminArticleColumns(c.Request.Context(), id)
	columnReply(c, d, e)
}
