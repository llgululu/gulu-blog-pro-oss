package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dop251/goja"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

// ExecutionResult holds the outcome of a JS pipeline execution.
type ExecutionResult struct {
	Status     string                 `json:"status"`
	OutputData map[string]interface{} `json:"output_data"`
	Error      string                 `json:"error"`
	Duration   int64                  `json:"duration"`
	ConsoleLog string                 `json:"console_log"`
}

// PipelineExecutor runs JS code using goja.
type PipelineExecutor struct{}

func NewPipelineExecutor() *PipelineExecutor {
	return &PipelineExecutor{}
}

// Execute runs the pipeline JS code and returns the result.
func (e *PipelineExecutor) Execute(ctx context.Context, pipeline *model.Pipeline, event Event, dataAccess *DataAccessProvider) *ExecutionResult {
	result := &ExecutionResult{}
	start := time.Now()

	timeout := time.Duration(pipeline.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if timeout > 60*time.Second {
		timeout = 60 * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	vm := goja.New()

	// Console buffer
	var consoleBuf strings.Builder
	writeConsole := func(message string) {
		remaining := pipelineLogLimit - consoleBuf.Len()
		if remaining > 0 {
			consoleBuf.WriteString(truncatePipelineText(message, remaining))
		}
	}

	// Inject console
	consoleObj := vm.NewObject()
	_ = consoleObj.Set("log", func(args ...interface{}) {
		writeConsole(fmt.Sprintln(args...))
	})
	_ = consoleObj.Set("warn", func(args ...interface{}) {
		writeConsole("[WARN] " + fmt.Sprintln(args...))
	})
	_ = consoleObj.Set("error", func(args ...interface{}) {
		writeConsole("[ERROR] " + fmt.Sprintln(args...))
	})
	_ = vm.Set("console", consoleObj)

	// Inject abort function
	aborted := false
	abortMsg := ""
	_ = vm.Set("abort", func(msg string) {
		aborted = true
		abortMsg = truncatePipelineText(msg, 5000)
		vm.Interrupt("pipeline aborted")
	})

	// Inject event object
	eventData := make(map[string]interface{})
	if event.Data != nil {
		eventData = pipelineData(event.Data)
	}
	eventObj := vm.NewObject()
	_ = eventObj.Set("name", event.Name)
	_ = eventObj.Set("data", eventData)
	_ = vm.Set("event", eventObj)

	// A test provider has no database handles and never sends HTTP requests.
	if dataAccess == nil {
		dataAccess = &DataAccessProvider{mocks: map[string]interface{}{}}
	}
	if dataAccess != nil {
		blogObj := vm.NewObject()
		_ = blogObj.Set("getArticle", func(id string) interface{} {
			return dataAccess.GetArticle(execCtx, id)
		})
		_ = blogObj.Set("getColumn", func(id string) interface{} {
			return dataAccess.GetColumn(execCtx, id)
		})
		_ = blogObj.Set("getCategory", func(id string) interface{} {
			return dataAccess.GetCategory(execCtx, id)
		})
		_ = blogObj.Set("getTag", func(id string) interface{} {
			return dataAccess.GetTag(execCtx, id)
		})
		_ = blogObj.Set("getComment", func(id string) interface{} {
			return dataAccess.GetComment(execCtx, id)
		})
		_ = blogObj.Set("getSiteConfig", func() interface{} {
			return dataAccess.GetSiteConfig(execCtx)
		})
		_ = blogObj.Set("httpGet", func(url string) interface{} {
			return dataAccess.HTTPGet(execCtx, url)
		})
		_ = blogObj.Set("httpPost", func(url string, body string) interface{} {
			return dataAccess.HTTPPost(execCtx, url, body)
		})
		_ = vm.Set("blog", blogObj)
	}

	// Timeout interrupt
	go func() {
		<-execCtx.Done()
		vm.Interrupt("execution timeout")
	}()

	// Execute
	script := pipeline.Code
	value, err := vm.RunString(script)

	result.Duration = time.Since(start).Milliseconds()
	result.ConsoleLog = strings.TrimRight(consoleBuf.String(), "\n")

	if aborted {
		result.Status = "aborted"
		result.Error = abortMsg
		return result
	}

	if execCtx.Err() != nil {
		result.Status = "timeout"
		result.Error = "流水线执行超时或请求已取消"
		return result
	}
	if err != nil {
		result.Status = "error"
		result.Error = truncatePipelineText(err.Error(), 5000)
		if strings.Contains(err.Error(), "timeout") {
			result.Status = "timeout"
		}
		return result
	}

	// Extract output
	result.Status = "success"
	result.OutputData = extractOutput(vm, value)
	if IsBeforeEvent(event.Name) {
		if result.OutputData == nil {
			result.OutputData = map[string]interface{}{}
		}
		if _, explicit := result.OutputData["data"]; !explicit {
			result.OutputData["data"] = eventObj.Get("data").Export()
		}
	}
	if result.OutputData != nil {
		encoded, marshalErr := json.Marshal(result.OutputData)
		if marshalErr != nil || len(encoded) > pipelineHTTPResponseLimit {
			result.Status = "error"
			result.Error = "流水线输出无法序列化或超过 1 MiB"
			result.OutputData = nil
		} else {
			result.OutputData = pipelineData(result.OutputData)
			if IsBeforeEvent(event.Name) {
				if _, ok := result.OutputData["data"].(map[string]interface{}); !ok {
					result.Status = "error"
					result.Error = "前置事件的 data 必须是对象"
					result.OutputData = nil
				}
			}
		}
	}

	return result
}

// ExecuteTest runs JS code without saving to DB.
func (e *PipelineExecutor) ExecuteTest(ctx context.Context, code string, trigger string, testData map[string]interface{}, mocks ...map[string]interface{}) *ExecutionResult {
	pipeline := &model.Pipeline{
		Code:    code,
		Trigger: trigger,
		Timeout: 10,
	}
	event := Event{
		Name: trigger,
		Data: testData,
	}
	mockData := map[string]interface{}{}
	if len(mocks) > 0 && mocks[0] != nil {
		mockData = pipelineData(mocks[0])
	}
	return e.Execute(ctx, pipeline, event, &DataAccessProvider{mocks: mockData})
}

func extractOutput(vm *goja.Runtime, value goja.Value) map[string]interface{} {
	if value == nil || value == goja.Undefined() || value == goja.Null() {
		return nil
	}

	// Try to export as map
	if obj, ok := value.Export().(map[string]interface{}); ok {
		return obj
	}

	// Try to handle string return (JSON)
	if s, ok := value.Export().(string); ok {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err == nil {
			return m
		}
		return map[string]interface{}{"result": s}
	}

	// Fallback: wrap in result key
	return map[string]interface{}{"result": fmt.Sprintf("%v", value.Export())}
}
