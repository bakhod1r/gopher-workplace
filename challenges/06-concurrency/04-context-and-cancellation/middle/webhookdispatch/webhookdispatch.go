// Package webhookdispatch — Gopher Workplace challenge.
package webhookdispatch

import (
	"context"

	_ "golang.org/x/sync/errgroup"
)

// Deliver POSTs one event to one subscriber endpoint.
type Deliver func(ctx context.Context, endpoint string) error

// DispatchEvent delivers a single event to every subscriber endpoint at once
// and reports whether the whole fan-out succeeded. The deliveries share one
// derived context, so the first endpoint that fails cancels the deliveries
// still in flight instead of letting them run against a fan-out that is already
// doomed.
//
// It returns nil when every endpoint accepted the event, the first error
// otherwise, and ctx.Err() when the request context was finished before any
// delivery started. An empty endpoint list is a no-op.
//
// Examples:
//
//	DispatchEvent(ctx, nil, deliver)                        => nil
//	DispatchEvent(ctx, ["a", "b"], deliver that accepts)    => nil
//	DispatchEvent(ctx, ["a", "bad"], deliver)               => the "bad" endpoint's error
func DispatchEvent(ctx context.Context, endpoints []string, deliver Deliver) error {
	// TODO(candidate): implement this.
	panic("not implemented")
}
