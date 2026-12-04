package handler

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
	"io"
	"sync"
	"time"
)

type AIEditorHandler struct{ editor *service.AIEditorService }

func NewAIEditorHandler(s *service.AIEditorService) *AIEditorHandler { return &AIEditorHandler{s} }
func WriteUIEvent(w io.Writer, event service.UIEvent) error {
	b, e := json.Marshal(event)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "data: %s\n\n", b)
	return e
}
func (h *AIEditorHandler) Chat(c *gin.Context) {
	var in service.EditorChatRequest
	if e := decodeAI(c, &in); e != nil {
		response.HandleAppError(c, e)
		return
	}
	var mu sync.Mutex
	started := false
	stop := make(chan struct{})
	var heartbeat sync.WaitGroup
	defer func() { close(stop); heartbeat.Wait() }()
	emit := func(v service.UIEvent) error {
		mu.Lock()
		defer mu.Unlock()
		if e := c.Request.Context().Err(); e != nil {
			return e
		}
		if !started {
			c.Header("Content-Type", "text/event-stream; charset=utf-8")
			c.Header("Cache-Control", "no-cache, no-store")
			c.Header("X-Accel-Buffering", "no")
			c.Header("x-vercel-ai-ui-message-stream", "v1")
			started = true
		}
		e := WriteUIEvent(c.Writer, v)
		c.Writer.Flush()
		return e
	}
	heartbeat.Add(1)
	go func() {
		defer heartbeat.Done()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-c.Request.Context().Done():
				return
			case <-ticker.C:
				mu.Lock()
				if started {
					_, _ = fmt.Fprint(c.Writer, ": heartbeat\n\n")
					c.Writer.Flush()
				}
				mu.Unlock()
			}
		}
	}()
	e := h.editor.Run(c.Request.Context(), c.GetString("userID"), in, emit)
	mu.Lock()
	wasStarted := started
	mu.Unlock()
	if e != nil {
		if !wasStarted {
			response.HandleAppError(c, response.ErrBadRequest(e.Error()))
			return
		}
		if c.Request.Context().Err() == nil {
			_ = emit(service.UIEvent{"type": "error", "errorText": e.Error()})
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if started && c.Request.Context().Err() == nil {
		_, _ = fmt.Fprint(c.Writer, "data: [DONE]\n\n")
		c.Writer.Flush()
	}
}
