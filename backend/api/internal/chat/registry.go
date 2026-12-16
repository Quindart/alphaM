package chat

import (
	"context"
	"sync"
)

// Registry allows one running stream per conversation and lets /cancel stop it (single api instance).
type Registry struct {
	mu      sync.Mutex
	running map[string]context.CancelFunc
}

func NewRegistry() *Registry { return &Registry{running: map[string]context.CancelFunc{}} }

func (r *Registry) Start(parent context.Context, convID string) (context.Context, func(), bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, busy := r.running[convID]; busy {
		return nil, nil, false
	}
	ctx, cancel := context.WithCancel(parent)
	r.running[convID] = cancel
	var once sync.Once
	release := func() {
		once.Do(func() {
			cancel()
			r.mu.Lock()
			delete(r.running, convID)
			r.mu.Unlock()
		})
	}
	return ctx, release, true
}

func (r *Registry) Cancel(convID string) bool {
	r.mu.Lock()
	cancel, ok := r.running[convID]
	r.mu.Unlock()
	if ok {
		cancel()
	}
	return ok
}
