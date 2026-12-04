package aiprovider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
)

func (c *Client) Stream(ctx context.Context, cfg model.AIModelConfig, in Request, emit func(string) error) (Result, error) {
	var result Result
	if e := ValidateURL(cfg.BaseURL, c.allow); e != nil {
		return result, e
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	payload := map[string]interface{}{"model": cfg.Model, "messages": in.Messages, "stream": true, "max_tokens": in.MaxTokens}
	if len(in.Tools) > 0 {
		payload["tools"] = in.Tools
		payload["tool_choice"] = "auto"
	}
	body, _ := json.Marshal(payload)
	toolParts := map[int]*ToolCall{}
	toolBytes := 0
	req, e := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(cfg.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if e != nil {
		return result, errors.New("API 地址无效")
	}
	if req.URL.Scheme == "http" {
		req = req.WithContext(context.WithValue(req.Context(), privateHTTPContextKey{}, true))
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	res, e := c.http.Do(req)
	if e != nil {
		if ctx.Err() != nil {
			return result, streamInterrupted(ctx, false)
		}
		return result, errors.New("模型服务连接失败，请检查模型服务和网络")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		if len(in.Tools) > 0 && (res.StatusCode == 400 || res.StatusCode == 422) {
			return result, errors.New("模型服务拒绝工具调用请求，请确认所选模型支持 Tool Calling，并检查兼容接口配置")
		}
		if res.StatusCode == 400 || res.StatusCode == 422 {
			return result, fmt.Errorf("模型服务拒绝本次参数（HTTP %d），请检查模型及最大输出 tokens 配置", res.StatusCode)
		}
		return result, fmt.Errorf("模型服务返回 HTTP %d，请检查地址、密钥、模型或额度", res.StatusCode)
	}

	var idleTimeout atomic.Bool
	timer := time.AfterFunc(45*time.Second, func() { idleTimeout.Store(true); cancel() })
	defer timer.Stop()
	scan := bufio.NewScanner(io.LimitReader(res.Body, 8<<20))
	scan.Buffer(make([]byte, 4096), 1<<20)
	data := ""
	dispatch := func() error {
		if data == "" {
			return nil
		}
		raw := strings.TrimSpace(data)
		data = ""
		if raw == "[DONE]" {
			result.EndMarker = true
			return nil
		}
		var v struct {
			Error   json.RawMessage `json:"error"`
			Choices []struct {
				Delta struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
					ToolCalls        []struct {
						Index    int          `json:"index"`
						ID       string       `json:"id"`
						Type     string       `json:"type"`
						Function ToolFunction `json:"function"`
					} `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(raw), &v) != nil {
			return errors.New("模型服务流格式无效，已保留现有内容")
		}
		if len(v.Error) > 0 && string(v.Error) != "null" {
			return errors.New("模型服务生成失败，请检查模型配置及额度；已保留现有内容")
		}
		for _, choice := range v.Choices {
			if choice.Delta.ReasoningContent != "" {
				result.HasReasoning = true
				result.ReasoningContent += choice.Delta.ReasoningContent
				timer.Reset(45 * time.Second)
			}
			for _, part := range choice.Delta.ToolCalls {
				if len(in.Tools) == 0 || part.Index < 0 || part.Index >= 8 {
					return errors.New("模型返回了未授权的工具调用")
				}
				toolBytes += len(part.Function.Arguments) + len(part.Function.Name) + len(part.ID)
				if toolBytes > 128<<10 {
					return errors.New("模型工具参数超过长度限制")
				}
				call := toolParts[part.Index]
				if call == nil {
					call = &ToolCall{Type: "function"}
					toolParts[part.Index] = call
				}
				call.ID += part.ID
				call.Function.Name += part.Function.Name
				call.Function.Arguments += part.Function.Arguments
				timer.Reset(45 * time.Second)
			}
			if choice.Delta.Content != "" {
				result.Content += choice.Delta.Content
				if strings.TrimSpace(choice.Delta.Content) != "" {
					result.HasText = true
				}
				timer.Reset(45 * time.Second)
				if e := emit(choice.Delta.Content); e != nil {
					return e
				}
			}
			if choice.FinishReason != "" {
				// Keep a bounded, known reason; never log arbitrary upstream text.
				switch choice.FinishReason {
				case "stop", "length", "content_filter", "tool_calls", "function_call", "insufficient_system_resource", "aborted":
					result.FinishReason = choice.FinishReason
				default:
					result.FinishReason = "unsupported"
				}
			}
		}
		return nil
	}
	for scan.Scan() {
		line := scan.Text()
		if line == "" {
			if e := dispatch(); e != nil {
				return result, e
			}
			// finish_reason is the model's terminal result. Waiting for a second
			// [DONE] marker incorrectly rejects gateways that close after it.
			if result.EndMarker || result.FinishReason != "" {
				break
			}
		} else if strings.HasPrefix(line, "data:") {
			if data != "" {
				data += "\n"
			}
			data += strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " ")
		}
	}
	if scan.Err() != nil {
		return result, streamInterrupted(ctx, idleTimeout.Load())
	}
	// Some gateways omit the final blank SSE line. Parse the complete final
	// JSON event before classifying EOF, without treating EOF as success.
	if e := dispatch(); e != nil {
		return result, e
	}
	if ctx.Err() != nil {
		return result, streamInterrupted(ctx, idleTimeout.Load())
	}
	if result.FinishReason == "tool_calls" && len(in.Tools) > 0 {
		for i := 0; i < len(toolParts); i++ {
			call := toolParts[i]
			if call == nil || call.ID == "" || call.Function.Name == "" || !json.Valid([]byte(call.Function.Arguments)) {
				return result, errors.New("模型工具参数不完整")
			}
			result.ToolCalls = append(result.ToolCalls, *call)
		}
		if len(result.ToolCalls) == 0 {
			return result, errors.New("模型未返回有效工具调用")
		}
		return result, nil
	}
	if e := completionError(result, in.MaxTokens); e != nil {
		return result, e
	}
	return result, nil
}

func streamInterrupted(ctx context.Context, idleTimeout bool) error {
	if idleTimeout {
		return errors.New("模型服务超过 45 秒未返回正文，生成已停止；已保留现有内容")
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return errors.New("生成请求超时，正文尚未完成；已保留现有内容")
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return errors.New("生成请求已取消；已保留现有内容")
	}
	return errors.New("模型服务连接中断，正文尚未完成；已保留现有内容")
}

func completionError(result Result, maxTokens int) error {
	switch result.FinishReason {
	case "stop":
		if result.HasText {
			return nil
		}
	case "length":
		if result.HasReasoning && !result.HasText {
			return fmt.Errorf("模型因长度限制在推理阶段停止，尚未返回正文（本次请求上限 %d tokens）；请缩短要求或调整模型", maxTokens)
		}
		return fmt.Errorf("模型因长度限制停止，正文尚未完成（本次请求上限 %d tokens）；已保留现有内容，请缩短目标篇幅或分章节生成", maxTokens)
	case "content_filter":
		return errors.New("模型服务因内容审核停止生成；已保留现有内容，请调整创作要求")
	case "tool_calls", "function_call":
		return errors.New("模型返回了工具调用而非正文，此创作功能不执行工具；已保留现有内容")
	case "insufficient_system_resource":
		return errors.New("模型服务资源不足，生成中断；已保留现有内容，请稍后手动重试")
	case "aborted":
		return errors.New("模型服务中止了生成；已保留现有内容")
	case "unsupported":
		return errors.New("模型返回了未支持的结束状态；已保留现有内容，请检查接口兼容性")
	case "":
		if result.EndMarker {
			return errors.New("模型服务未返回结束原因，无法确认正文是否完整；已保留现有内容")
		}
		return errors.New("模型服务在返回结束信号前关闭了连接；已保留现有内容")
	}
	if result.HasReasoning {
		return errors.New("模型仅返回推理内容，没有返回可用正文；原文已保留，请调整模型")
	}
	return errors.New("模型没有返回可用正文；原文已保留")
}
