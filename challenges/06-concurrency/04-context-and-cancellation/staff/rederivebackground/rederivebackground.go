// Package rederivebackground — Gopher Workplace challenge.
package rederivebackground

import (
	"context"
	"errors"
	"time"
)

// ErrAttemptsExhausted reports that every attempt failed without the caller
// giving up first.
var ErrAttemptsExhausted = errors.New("rederivebackground: attempts exhausted")

// Attempt performs one try against the upstream service.
type Attempt func(ctx context.Context, attempt int) error

// Call runs the retry ladder for one upstream request. Each attempt gets its
// own timeout so a stalled attempt cannot eat the whole budget — and every
// attempt must still die the moment the caller gives up, because the caller
// giving up is the common case on a request path.
//
// Examples:
//
//	Call(ctx, 3, time.Second, alwaysOK)      => nil
//	Call(cancelledCtx, 3, time.Second, work) => context.Canceled
//	Call(ctx, 2, time.Second, alwaysFails)   => ErrAttemptsExhausted
func Call(ctx context.Context, attempts int, perAttempt time.Duration, do Attempt) error {
	if attempts <= 0 {
		return ErrAttemptsExhausted
	}

	for i := 1; i <= attempts; i++ {
		// CHANGE CODE BELOW THIS LINE
		attemptCtx, cancel := context.WithTimeout(context.Background(), perAttempt)
		// CHANGE CODE ABOVE THIS LINE

		err := do(attemptCtx, i)
		cancel()

		if err == nil {
			return nil
		}
		if parentErr := ctx.Err(); parentErr != nil {
			return parentErr
		}
	}
	return ErrAttemptsExhausted
}
