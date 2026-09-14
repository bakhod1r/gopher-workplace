// Package shutdowndrain — Gopher Workplace challenge.
package shutdowndrain

import (
	"context"
	"time"
)

// Flush writes whatever is still buffered to durable storage.
type Flush func(ctx context.Context) error

// DrainOnShutdown runs the final flush after SIGTERM. By the time it is called
// the server context is already cancelled — that is what stopped the request
// handlers. The flush is the opposite case: it exists precisely *because*
// shutdown started, so it needs a working context with its own grace budget,
// while still inheriting the request-scoped values on the server context.
//
// Examples:
//
//	DrainOnShutdown(cancelled ctx, 5s, flush) => nil, flush ran with a live context
//	DrainOnShutdown(cancelled ctx, 5s, failing flush) => errDiskFull
//	DrainOnShutdown(cancelled ctx, 0, flush honouring its context) => context.DeadlineExceeded
func DrainOnShutdown(ctx context.Context, grace time.Duration, flush Flush) error {
	// CHANGE CODE BELOW THIS LINE
	flushCtx, cancel := context.WithTimeout(ctx, grace)
	// CHANGE CODE ABOVE THIS LINE
	defer cancel()
	return flush(flushCtx)
}
