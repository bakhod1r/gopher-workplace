// Package watchregistry — Gopher Workplace challenge.
package watchregistry

import (
	"context"
	"sync"
	"sync/atomic"
)

// Registry lets subscription handlers register a callback that runs when the
// subscriber's context is cancelled. The registry lives for the lifetime of
// the process and sees millions of short-lived subscriptions, so a
// registration that is never taken back off its context is a permanent leak on
// a permanent object.
type Registry struct {
	mu    sync.Mutex
	stops map[string]func() bool
	fired atomic.Int64
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{stops: map[string]func() bool{}}
}

// Watch arranges for onCancel to run when ctx is cancelled, under the given
// subscription id.
//
// Examples:
//
//	r.Watch(ctx, "sub-1", fn); cancel()  => fn runs
func (r *Registry) Watch(ctx context.Context, id string, onCancel func()) {
	stop := context.AfterFunc(ctx, func() {
		r.fired.Add(1)
		onCancel()
	})
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.stops[id]; ok {
		old()
	}
	r.stops[id] = stop
}

// Unwatch ends a subscription: the callback must not run afterwards, and the
// registration must be taken back off the subscriber's context.
//
// Examples:
//
//	r.Watch(ctx, "sub-1", fn); r.Unwatch("sub-1"); cancel()  => fn does not run
func (r *Registry) Unwatch(id string) {
	r.mu.Lock()
	stop, ok := r.stops[id]
	delete(r.stops, id)
	r.mu.Unlock()
	if !ok {
		return
	}
	// CHANGE CODE BELOW THIS LINE
	_ = stop
	// CHANGE CODE ABOVE THIS LINE
}

// Fired reports how many callbacks the registry has run.
func (r *Registry) Fired() int64 { return r.fired.Load() }

// Len reports how many subscriptions are registered.
func (r *Registry) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.stops)
}
