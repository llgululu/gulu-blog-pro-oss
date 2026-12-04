package service

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Event represents a system event that can trigger pipelines.
type Event struct {
	Name string                 // e.g. "article.create.before"
	Data map[string]interface{} // event payload
}

// EventBus dispatches events to matching pipelines.
type EventBus struct {
	ps              *PipelineService
	pipelineLogRepo interface {
		// minimal interface to avoid import cycle — we call via PipelineService
	}
	mu sync.RWMutex
}

func NewEventBus() *EventBus {
	return &EventBus{}
}

func (bus *EventBus) SetPipelineService(ps *PipelineService) {
	bus.mu.Lock()
	defer bus.mu.Unlock()
	bus.ps = ps
}

// EmitBefore dispatches a "before" event synchronously.
// Returns: (modified data, whether to abort, error)
func (bus *EventBus) EmitBefore(ctx context.Context, event Event) (map[string]interface{}, bool, error) {
	bus.mu.RLock()
	ps := bus.ps
	bus.mu.RUnlock()

	if ps == nil {
		return event.Data, false, nil
	}

	event.Data = pipelineData(event.Data)
	return ps.DispatchBefore(ctx, event)
}

// Emit dispatches an "after" event asynchronously (goroutine).
// Uses context.Background() since the original request context will be cancelled.
func (bus *EventBus) Emit(_ context.Context, event Event) {
	bus.mu.RLock()
	ps := bus.ps
	bus.mu.RUnlock()

	if ps == nil {
		return
	}

	event.Data = pipelineData(event.Data)
	go ps.DispatchAfter(context.Background(), event)
}

// EmitManual triggers a specific pipeline by ID with custom params.
func (bus *EventBus) EmitManual(ctx context.Context, pipelineID primitive.ObjectID, params map[string]interface{}) error {
	bus.mu.RLock()
	ps := bus.ps
	bus.mu.RUnlock()

	if ps == nil {
		return nil
	}

	return ps.ManualTrigger(ctx, pipelineID, params)
}
