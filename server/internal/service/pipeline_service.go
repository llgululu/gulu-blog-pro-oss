package service

import (
	"context"
	"log"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type PipelineService struct {
	pipelineRepo    *repository.PipelineRepository
	pipelineLogRepo *repository.PipelineLogRepository
	executor        *PipelineExecutor
	dataAccess      *DataAccessProvider
}

func NewPipelineService(
	pipelineRepo *repository.PipelineRepository,
	pipelineLogRepo *repository.PipelineLogRepository,
	dataAccess *DataAccessProvider,
) *PipelineService {
	return &PipelineService{
		pipelineRepo:    pipelineRepo,
		pipelineLogRepo: pipelineLogRepo,
		executor:        NewPipelineExecutor(),
		dataAccess:      dataAccess,
	}
}

// --- CRUD ---

func (s *PipelineService) Create(ctx context.Context, req *model.CreatePipelineRequest) (*model.Pipeline, error) {
	if !validPipelineTrigger(req.Trigger) {
		return nil, response.ErrBadRequest("不支持的流水线触发事件")
	}
	p := &model.Pipeline{
		Name:        req.Name,
		Description: req.Description,
		Trigger:     req.Trigger,
		Code:        req.Code,
		Enabled:     true,
		Timeout:     10,
		SortOrder:   0,
	}
	if req.Enabled != nil {
		p.Enabled = *req.Enabled
	}
	if req.Timeout != nil {
		p.Timeout = *req.Timeout
	}
	if p.Timeout <= 0 {
		p.Timeout = 10
	}
	if p.Timeout > 60 {
		p.Timeout = 60
	}
	if req.SortOrder != nil {
		p.SortOrder = *req.SortOrder
	}
	if err := s.pipelineRepo.Create(ctx, p); err != nil {
		return nil, response.ErrInternal("创建流水线失败")
	}
	return p, nil
}

func (s *PipelineService) GetByID(ctx context.Context, id primitive.ObjectID) (*model.Pipeline, error) {
	p, err := s.pipelineRepo.FindByID(ctx, id)
	if err != nil {
		return nil, response.ErrNotFound("流水线不存在")
	}
	return p, nil
}

func (s *PipelineService) List(ctx context.Context, page, pageSize int64) ([]model.Pipeline, int64, error) {
	list, total, err := s.pipelineRepo.FindAll(ctx, page, pageSize)
	if err != nil {
		return nil, 0, response.ErrInternal("获取流水线列表失败")
	}
	return list, total, nil
}

func (s *PipelineService) Update(ctx context.Context, id primitive.ObjectID, req *model.UpdatePipelineRequest) (*model.Pipeline, error) {
	update := bson.M{}
	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.Description != nil {
		update["description"] = *req.Description
	}
	if req.Trigger != nil {
		if !validPipelineTrigger(*req.Trigger) {
			return nil, response.ErrBadRequest("不支持的流水线触发事件")
		}
		update["trigger"] = *req.Trigger
	}
	if req.Code != nil {
		update["code"] = *req.Code
	}
	if req.Enabled != nil {
		update["enabled"] = *req.Enabled
	}
	if req.Timeout != nil {
		t := *req.Timeout
		if t <= 0 {
			t = 10
		}
		if t > 60 {
			t = 60
		}
		update["timeout"] = t
	}
	if req.SortOrder != nil {
		update["sort_order"] = *req.SortOrder
	}

	if len(update) == 0 {
		return s.pipelineRepo.FindByID(ctx, id)
	}

	if err := s.pipelineRepo.Update(ctx, id, update); err != nil {
		return nil, response.ErrInternal("更新流水线失败")
	}
	return s.pipelineRepo.FindByID(ctx, id)
}

func (s *PipelineService) Delete(ctx context.Context, id primitive.ObjectID) error {
	if err := s.pipelineRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除流水线失败")
	}
	// Also delete associated logs
	_ = s.pipelineLogRepo.DeleteByPipelineID(ctx, id)
	return nil
}

func (s *PipelineService) ToggleEnabled(ctx context.Context, id primitive.ObjectID) (*model.Pipeline, error) {
	p, err := s.pipelineRepo.FindByID(ctx, id)
	if err != nil {
		return nil, response.ErrNotFound("流水线不存在")
	}
	newEnabled := !p.Enabled
	if err := s.pipelineRepo.Update(ctx, id, bson.M{"enabled": newEnabled}); err != nil {
		return nil, response.ErrInternal("切换状态失败")
	}
	p.Enabled = newEnabled
	return p, nil
}

// --- Event Dispatch ---

// DispatchBefore runs all matching "before" pipelines synchronously.
// Returns (modified data, whether to abort, error).
func (s *PipelineService) DispatchBefore(ctx context.Context, event Event) (map[string]interface{}, bool, error) {
	pipelines, err := s.pipelineRepo.FindByTrigger(ctx, event.Name)
	if err != nil || len(pipelines) == 0 {
		return event.Data, false, nil
	}

	event.Data = pipelineData(event.Data)
	data := event.Data
	for _, p := range pipelines {
		result := s.executor.Execute(ctx, &p, event, s.dataAccess)
		s.saveLog(ctx, &p, event.Name, result, data)

		if result.Status == "aborted" {
			return data, true, nil
		}
		if result.Status == "error" || result.Status == "timeout" {
			log.Printf("[Pipeline] before hook error in %s (%s): %s", p.Name, result.Status, result.Error)
			continue
		}

		// Merge output data back into event data for chaining
		if result.OutputData != nil {
			if modified, ok := result.OutputData["data"]; ok {
				if m, ok := modified.(map[string]interface{}); ok {
					data = pipelineData(m)
					event.Data = data
				}
			}
		}
	}

	return data, false, nil
}

// DispatchAfter runs all matching "after" pipelines asynchronously.
func (s *PipelineService) DispatchAfter(ctx context.Context, event Event) {
	pipelines, err := s.pipelineRepo.FindByTrigger(ctx, event.Name)
	if err != nil || len(pipelines) == 0 {
		return
	}

	for _, p := range pipelines {
		result := s.executor.Execute(ctx, &p, event, s.dataAccess)
		s.saveLog(ctx, &p, event.Name, result, event.Data)

		if result.Status != "success" {
			log.Printf("[Pipeline] after hook error in %s (%s): %s", p.Name, result.Status, result.Error)
		}
	}
}

// --- Manual Trigger & Test ---

func (s *PipelineService) ManualTrigger(ctx context.Context, pipelineID primitive.ObjectID, params map[string]interface{}) error {
	p, err := s.pipelineRepo.FindByID(ctx, pipelineID)
	if err != nil {
		return response.ErrNotFound("流水线不存在")
	}

	event := Event{
		Name: "manual",
		Data: pipelineData(params),
	}
	result := s.executor.Execute(ctx, p, event, s.dataAccess)
	s.saveLog(ctx, p, "manual", result, event.Data)

	if result.Status != "success" {
		return response.ErrInternal("流水线执行失败: " + result.Error)
	}
	return nil
}

func (s *PipelineService) TestRun(ctx context.Context, req *model.TestRunRequest) *ExecutionResult {
	if req.Trigger == "" {
		req.Trigger = "manual"
	}
	if !validPipelineTrigger(req.Trigger) {
		return &ExecutionResult{Status: "error", Error: "不支持的流水线触发事件"}
	}
	return s.executor.Execute(ctx, &model.Pipeline{Code: req.Code, Timeout: req.Timeout}, Event{Name: req.Trigger, Data: req.TestData}, &DataAccessProvider{mocks: pipelineData(req.MockData)})
}

// --- Logs ---

func (s *PipelineService) ListLogs(ctx context.Context, pipelineID primitive.ObjectID, page, pageSize int64) ([]model.PipelineLog, int64, error) {
	logs, total, err := s.pipelineLogRepo.FindByPipelineID(ctx, pipelineID, page, pageSize)
	if err != nil {
		return nil, 0, response.ErrInternal("获取执行日志失败")
	}
	return logs, total, nil
}

func (s *PipelineService) ListAllLogs(ctx context.Context, page, pageSize int64, pipelineID *primitive.ObjectID, status string) ([]model.PipelineLog, int64, error) {
	logs, total, err := s.pipelineLogRepo.FindAll(ctx, page, pageSize, pipelineID, status)
	if err != nil {
		return nil, 0, response.ErrInternal("获取执行日志失败")
	}
	return logs, total, nil
}

func (s *PipelineService) saveLog(ctx context.Context, p *model.Pipeline, event string, result *ExecutionResult, inputData map[string]interface{}) {
	// A cancelled request must not discard the timeout/error audit record.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	inputJSON := pipelineJSON(inputData)
	outputJSON := pipelineJSON(result.OutputData)
	consoleLog := truncatePipelineText(result.ConsoleLog, pipelineLogLimit)
	errMsg := truncatePipelineText(result.Error, 5000)

	pipeLog := &model.PipelineLog{
		PipelineID:   p.ID,
		PipelineName: p.Name,
		Event:        event,
		Status:       result.Status,
		InputData:    inputJSON,
		OutputData:   outputJSON,
		Error:        errMsg,
		Duration:     result.Duration,
		ConsoleLog:   consoleLog,
		CreatedAt:    time.Now(),
	}

	if err := s.pipelineLogRepo.Create(ctx, pipeLog); err != nil {
		log.Printf("[Pipeline] failed to save log: %v", err)
	}
}

// IsBeforeEvent checks if the event name ends with ".before"
func IsBeforeEvent(name string) bool {
	return strings.HasSuffix(name, ".before")
}

// IsAfterEvent checks if the event name ends with ".after"
func IsAfterEvent(name string) bool {
	return strings.HasSuffix(name, ".after")
}

func (s *PipelineService) ClearAllLogs(ctx context.Context) error {
	if err := s.pipelineLogRepo.DeleteAll(ctx); err != nil {
		return response.ErrInternal("清空执行日志失败")
	}
	return nil
}
