# Deregistered but Still Running

## Intuition

A map of cancel funcs is a list of promises to call them. Deleting the entry keeps the map tidy and breaks the promise: the goroutine is still looping, the context is still live, the credentials are still in memory — and the only handle you had on any of it has just been discarded.

## Approach

1. Read the cancel func out of the map before deleting.
2. Call it, then delete the entry, both under the mutex.
3. Return `false` for a tenant that is not registered.
4. `Start` already does the same thing on the restart path — the two must agree.

## Solution

```go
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

	cancel, ok := r.running[tenant]
	if !ok {
		return false
	}
	cancel()
	delete(r.running, tenant)
	return true
}

// Running reports how many tenants are registered.
func (r *Refresher) Running() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.running)
}
```

## Walkthrough

- `stop_one_of_three` starts three tenants and stops `globex`.
- The defect deletes the map entry and returns true, so `Running()` reports 2 and everything looks correct.
- The test still holds `globex`'s context and waits for it to end; the bounded wait runs out and reports the loop that is still running.
- Calling `cancel()` before the delete finishes that context with `context.Canceled`, while `acme` and `initech` stay live.

## Pitfalls

- The defect: `Stop` deletes the registry entry without calling the tenant's cancel func. Fix: call `cancel()` first, then delete.
- Calling `cancel()` outside the mutex, racing a concurrent `Start` for the same tenant.
- Cancelling a shared parent instead of the tenant's own child, stopping every tenant at once.
- Skipping the cancel on the restart path in `Start`, which leaks one context per restart instead of per stop.
