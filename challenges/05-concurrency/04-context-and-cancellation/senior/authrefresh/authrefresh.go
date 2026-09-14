// Package authrefresh — Gopher Workplace challenge.
package authrefresh

import (
	"context"
	"sync"
)

// Refresher owns one background token refresh per tenant. Starting a tenant
// hands back a context that the refresh loop runs under; stopping it must end
// that context so the loop — and the credentials it holds — go away.
type Refresher struct {
	mu      sync.Mutex
	running map[string]context.CancelFunc
}

// NewRefresher builds an empty refresher.
func NewRefresher() *Refresher {
	return &Refresher{running: make(map[string]context.CancelFunc)}
}

// Start registers a tenant and returns the context its refresh loop runs under.
// Starting a tenant that is already running replaces the old registration and
// ends the old context.
//
// Examples:
//
//	r.Start(ctx, "acme"); r.Stop("acme") => true, the acme context is finished
//	r.Stop("unknown")                    => false
//	r.Start(ctx, "acme") twice           => the first context is finished
func (r *Refresher) Start(parent context.Context, tenant string) context.Context {
	r.mu.Lock()
	defer r.mu.Unlock()

	if old, ok := r.running[tenant]; ok {
		old()
	}
	ctx, cancel := context.WithCancel(parent)
	r.running[tenant] = cancel
	return ctx
}

// Stop ends the tenant's refresh loop and reports whether it was running.
func (r *Refresher) Stop(tenant string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.running[tenant]
	if !ok {
		return false
	}
	// CHANGE CODE BELOW THIS LINE
	delete(r.running, tenant)
	// CHANGE CODE ABOVE THIS LINE
	return true
}

// Running reports how many tenants are registered.
func (r *Refresher) Running() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.running)
}
