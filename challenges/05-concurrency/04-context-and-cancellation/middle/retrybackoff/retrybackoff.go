// Package retrybackoff — Gopher Workplace challenge.
package retrybackoff

import (
	"context"
	"time"
)

// Publish pushes the outbox record to the message broker once.
type Publish func(ctx context.Context) error

// Sleep waits for d or until ctx ends, whichever comes first, and reports
// ctx.Err() if the context won. Production code passes a wrapper around
// time.After and ctx.Done(); tests pass a clock they control.
type Sleep func(ctx context.Context, d time.Duration) error

// PublishWithBackoff republishes an outbox record until the broker accepts it,
// doubling the wait after every rejection. The waiting is the dangerous part:
// an uncancellable sleep between attempts is dead time in which a shutdown or a
// client hang-up cannot be noticed, so the backoff is itself performed against
// the context and a cancelled wait ends the retry loop immediately.
//
// The final attempt is never followed by a wait — sleeping after the last try
// only delays the error.
//
// It returns the number of attempts made and the outcome: nil on success, the
// last broker error once the attempts run out, or the reason the context ended.
//
// Examples:
//
//	PublishWithBackoff(ctx, 3, time.Second, publish accepted on try 2, sleep) => 2, nil
//	PublishWithBackoff(ctx, 2, time.Second, publish always rejected, sleep)   => 2, the broker error
//	PublishWithBackoff(cancelled ctx, 3, time.Second, publish, sleep)         => 0, context.Canceled
func PublishWithBackoff(ctx context.Context, attempts int, base time.Duration, publish Publish, sleep Sleep) (int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
