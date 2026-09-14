// Package sleepcancel — Gopher Workplace challenge.
package sleepcancel

import (
	"context"
	"time"
)

// Backoff waits for d, or until ctx is done — whichever comes first. It reports
// nil if the wait completed and ctx.Err() if the context ended first.
//
// Retry backoffs grow into seconds, and during a rolling restart every worker
// is somewhere inside one. A backoff that cannot be interrupted turns a
// two-second shutdown into a thirty-second one, and the orchestrator kills the
// process instead of letting it drain.
//
// Examples:
//
//	Backoff(ctx, time.Millisecond)     => nil after ~1ms
//	cancel() during a 30s backoff      => context.Canceled, immediately
func Backoff(ctx context.Context, d time.Duration) error {
	// CHANGE CODE BELOW THIS LINE
	time.Sleep(d)

	return ctx.Err()
	// CHANGE CODE ABOVE THIS LINE
}
