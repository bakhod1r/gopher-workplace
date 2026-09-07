// Package consumerdrain — Gopher Workplace challenge.
package consumerdrain

import (
	"context"
	"time"
)

// Fetch pulls the next message off the queue. It reports ok=false when the
// queue is empty and the consumer may stop.
type Fetch func(ctx context.Context) (message string, ok bool)

// Handle processes one message and acknowledges it. A message whose handler is
// interrupted half-way is redelivered later, so handlers must be allowed to
// finish.
type Handle func(ctx context.Context, message string) error

// DrainQueue runs a queue consumer that shuts down cleanly. Cancelling ctx is
// the signal to stop *taking* work: the loop stops fetching. It is not a signal
// to abandon the message already in flight — that one runs on a context
// detached from the shutdown, bounded by its own grace period, so the broker
// gets an ack instead of a redelivery.
//
// It returns the number of messages handled and why the consumer stopped: nil
// when the queue ran dry, ctx.Err() on shutdown, or the handler's error.
//
// Examples:
//
//	DrainQueue(ctx, empty queue, handle, time.Second)          => 0, nil
//	DrainQueue(ctx, 3 messages, handle, time.Second)           => 3, nil
//	DrainQueue(ctx, queue, handler that trips shutdown, 1s)    => 1, context.Canceled
func DrainQueue(ctx context.Context, fetch Fetch, handle Handle, grace time.Duration) (int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
