package handler

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/service"
	"sync"
	"time"
)

type AIWritingHandler struct{ writing *service.AIWritingService }

func NewAIWritingHandler(s *service.AIWritingService) *AIWritingHandler { return &AIWritingHandler{s} }
func (h *AIWritingHandler) Stream(stage string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in service.WritingRequest
		if e := decodeAI(c, &in); e != nil {
			response.HandleAppError(c, e)
			return
		}
		started := false
		var mu sync.Mutex
		stop := make(chan struct{})
		var heartbeat sync.WaitGroup
		heartbeat.Add(1)
		defer func() { close(stop); heartbeat.Wait() }()
		emit := func(v service.WritingEvent) error {
			mu.Lock()
			defer mu.Unlock()
			if e := c.Request.Context().Err(); e != nil {
				return e
			}
			if !started {
				c.Header("Content-Type", "text/event-stream; charset=utf-8")
				c.Header("Cache-Control", "no-cache, no-store")
				c.Header("X-Accel-Buffering", "no")
				started = true
			}
			b, _ := json.Marshal(v)
			_, e := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", v.Type, b)
			c.Writer.Flush()
			return e
		}
		go func() {
			defer heartbeat.Done()
			t := time.NewTicker(15 * time.Second)
			defer t.Stop()
			for {
				select {
				case <-stop:
					return
				case <-c.Request.Context().Done():
					return
				case <-t.C:
					mu.Lock()
					if started {
						_, _ = fmt.Fprint(c.Writer, ": heartbeat\n\n")
						c.Writer.Flush()
					}
					mu.Unlock()
				}
			}
		}()
		e := h.writing.Run(c.Request.Context(), c.GetString("userID"), stage, in, emit)
		if e != nil {
			mu.Lock()
			wasStarted := started
			mu.Unlock()
			if !wasStarted {
				response.HandleAppError(c, e)
			} else if c.Request.Context().Err() == nil {
				_ = emit(service.WritingEvent{Type: "error", RequestID: in.RequestID, Code: 50000, Message: e.Error()})
			}
		}
	}
}
