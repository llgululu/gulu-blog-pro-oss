package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
)

type PipelineHandler struct {
	pipelineService *service.PipelineService
}

func NewPipelineHandler(pipelineService *service.PipelineService) *PipelineHandler {
	return &PipelineHandler{pipelineService: pipelineService}
}

// GET /api/admin/pipelines
func (h *PipelineHandler) AdminList(c *gin.Context) {
	params := response.GetPaginationParams(c)
	list, total, err := h.pipelineService.List(c.Request.Context(), params.Page, params.PageSize)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, list, total, params)
}

// GET /api/admin/pipelines/:id
func (h *PipelineHandler) AdminGet(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的流水线ID")
		return
	}
	p, err := h.pipelineService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, p)
}

// POST /api/admin/pipelines
func (h *PipelineHandler) AdminCreate(c *gin.Context) {
	var req model.CreatePipelineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}
	p, err := h.pipelineService.Create(c.Request.Context(), &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, p)
}

// PUT /api/admin/pipelines/:id
func (h *PipelineHandler) AdminUpdate(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的流水线ID")
		return
	}
	var req model.UpdatePipelineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}
	p, err := h.pipelineService.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, p)
}

// DELETE /api/admin/pipelines/:id
func (h *PipelineHandler) AdminDelete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的流水线ID")
		return
	}
	if err := h.pipelineService.Delete(c.Request.Context(), id); err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

// PUT /api/admin/pipelines/:id/toggle
func (h *PipelineHandler) AdminToggle(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的流水线ID")
		return
	}
	p, err := h.pipelineService.ToggleEnabled(c.Request.Context(), id)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, p)
}

// GET /api/admin/pipelines/:id/logs
func (h *PipelineHandler) AdminLogs(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的流水线ID")
		return
	}
	params := response.GetPaginationParams(c)
	logs, total, err := h.pipelineService.ListLogs(c.Request.Context(), id, params.Page, params.PageSize)
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, logs, total, params)
}

// GET /api/admin/pipeline-logs
func (h *PipelineHandler) AdminAllLogs(c *gin.Context) {
	params := response.GetPaginationParams(c)
	var pipelineID *primitive.ObjectID
	if pid := c.Query("pipeline_id"); pid != "" {
		oid, err := primitive.ObjectIDFromHex(pid)
		if err == nil {
			pipelineID = &oid
		}
	}
	logs, total, err := h.pipelineService.ListAllLogs(c.Request.Context(), params.Page, params.PageSize, pipelineID, c.Query("status"))
	if err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessPaginated(c, logs, total, params)
}

// POST /api/admin/pipelines/:id/trigger
func (h *PipelineHandler) AdminTrigger(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "无效的流水线ID")
		return
	}
	var req model.ManualTriggerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// params are optional
		req.Params = nil
	}
	if err := h.pipelineService.ManualTrigger(c.Request.Context(), id, req.Params); err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.SuccessWithMessage(c, "触发成功", nil)
}

// POST /api/admin/pipelines/test
func (h *PipelineHandler) AdminTestRun(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2*1024*1024)
	var req model.TestRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrCodeBadRequest, "请求参数错误")
		return
	}
	result := h.pipelineService.TestRun(c.Request.Context(), &req)
	response.Success(c, result)
}

// DELETE /api/admin/pipeline-logs
func (h *PipelineHandler) AdminClearAllLogs(c *gin.Context) {
	if err := h.pipelineService.ClearAllLogs(c.Request.Context()); err != nil {
		response.HandleAppError(c, err)
		return
	}
	response.Success(c, nil)
}
