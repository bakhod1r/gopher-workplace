// Package cachewarm — Gopher Workplace challenge.
package cachewarm

import (
	"context"
	"time"
)

// contextKey is the unexported type this package uses for its context values,
// so no other package can collide with it.
type contextKey string

// TenantKey addresses the tenant slug carried on every request context.
const TenantKey contextKey = "tenant"

// Serve renders the response for the current request.
type Serve func(ctx context.Context) (string, error)

// Warm repopulates the read-through cache for the tenant on the context.
type Warm func(ctx context.Context) error

// ServeAndWarm renders a page and then refreshes the cache entry behind it. The
// refresh must survive the request that triggered it: the browser has its
// answer and may disconnect at any moment, but abandoning a half-written cache
// entry would leave the next reader with a stale row. The refresh therefore
// runs on a context detached from the request's cancellation yet still carrying
// its values, under a budget of its own so it cannot run forever.
//
// The refresh is best-effort: its error never reaches the caller. A request
// whose rendering failed skips the refresh entirely.
//
// Examples:
//
//	ServeAndWarm(ctx, renders "page", warm, time.Second)          => "page", nil
//	ServeAndWarm(ctx, renderer that fails, warm, time.Second)     => "", the render error (no refresh)
//	ServeAndWarm(cancelled ctx, renderer, warm, time.Second)      => "", context.Canceled
func ServeAndWarm(ctx context.Context, serve Serve, warm Warm, budget time.Duration) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
