// Package throttlegate — Gopher Workplace challenge.
package throttlegate

import (
	"context"
)

// Query runs the expensive analytics query once a slot has been acquired.
type Query func(ctx context.Context) (string, error)

// RunThrottled admits a request to the analytics backend only when a
// concurrency slot is free. The slots channel is the semaphore: a value in it
// is a permit, taking one is acquiring, putting it back is releasing.
//
// Waiting for a permit is the part that must stay cancellable. A request whose
// client has already left must not sit in the admission queue, and it certainly
// must not take a permit it is about to waste — so the wait watches ctx.Done()
// alongside the semaphore, and a request that arrives already finished never
// queues at all.
//
// The permit is returned on every path once acquired, including when the query
// fails.
//
// Examples:
//
//	RunThrottled(ctx, slots with a free permit, query) => the query's result
//	RunThrottled(ctx, saturated slots, query)          => "", context.Canceled once the client leaves
//	RunThrottled(cancelled ctx, free slots, query)     => "", context.Canceled (no permit taken)
func RunThrottled(ctx context.Context, slots chan struct{}, query Query) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
