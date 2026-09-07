// Package subscriptionmerge — Gopher Workplace challenge.
package subscriptionmerge

import (
	"context"
	"errors"
)

// ErrServerShutdown reports that the subscription ended because the process is
// going away, not because the client disconnected.
var ErrServerShutdown = errors.New("server shutting down")

// Serve pumps the websocket subscription until its context ends.
type Serve func(ctx context.Context) error

// ServeSubscription runs one websocket subscription that has two independent
// reasons to end: the client's connection context, and the process-wide
// shutdown context. Neither is the parent of the other, so the subscription
// needs a context that ends when *either* does — and it must be able to tell
// the operator which one it was.
//
// The merged context is cancelled with a cause, so a shutdown is reported as an
// error wrapping ErrServerShutdown while a client hang-up stays plain
// context.Canceled. If the shutdown has already begun the subscription is
// refused outright.
//
// Examples:
//
//	ServeSubscription(ctx, live shutdown ctx, serve) => whatever serve returns
//	ServeSubscription(ctx, shutdown ctx that fires, serve) => error wrapping ErrServerShutdown
//	ServeSubscription(cancelled ctx, live shutdown ctx, serve) => context.Canceled
func ServeSubscription(ctx, shutdown context.Context, serve Serve) error {
	// TODO(candidate): implement this.
	panic("not implemented")
}
