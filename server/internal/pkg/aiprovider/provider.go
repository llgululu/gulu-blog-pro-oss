package aiprovider

import (
	"context"
	"errors"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"net/http"
	"time"
)

type Message struct {
	Role             string     `json:"role"`
	Content          string     `json:"content"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string     `json:"tool_call_id,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
}
type Request struct {
	Messages  []Message
	MaxTokens int
	Tools     []ToolDefinition
}
type Result struct {
	FinishReason     string
	HasText          bool
	HasReasoning     bool
	EndMarker        bool
	ToolCalls        []ToolCall
	Content          string
	ReasoningContent string
}
type Client struct {
	http  *http.Client
	allow []string
}

func NewClient(allow []string) *Client {
	return &Client{allow: allow, http: &http.Client{Transport: safeTransport(allow), CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *Client) Test(ctx context.Context, cfg model.AIModelConfig) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	confirmed := errors.New("connection confirmed")
	_, e := c.Stream(ctx, cfg, Request{Messages: []Message{{Role: "user", Content: "Reply OK"}}, MaxTokens: 256}, func(string) error { return confirmed })
	if errors.Is(e, confirmed) {
		return nil
	}
	return e
}

// Tool messages are retained server-side, including provider reasoning context.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}
type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
type ToolDefinition struct {
	Type     string             `json:"type"`
	Function FunctionDefinition `json:"function"`
}
type FunctionDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}
