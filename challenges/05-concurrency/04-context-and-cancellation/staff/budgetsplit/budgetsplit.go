// Package budgetsplit — Gopher Workplace challenge.
package budgetsplit

import (
	"context"
	"time"
)

// Retry calls attempt until it succeeds or the operation's budget runs out, and
// reports the last error.
//
// total is the budget for the *whole* operation, retries included — it is what
// this service promised its own caller. Each attempt may use what is left of
// that budget and no more, so a hanging backend costs one budget, not one
// budget per attempt.
//
// Examples:
//
//	total = 100ms, 5 attempts, every attempt hangs  => returns after about 100ms
func Retry(ctx context.Context, total time.Duration, attempts int, attempt func(ctx context.Context) error) error {
	// CHANGE CODE BELOW THIS LINE
	// perAttempt bounds one attempt.
	perAttempt := func(ctx context.Context) (context.Context, context.CancelFunc) {
		return context.WithTimeout(ctx, total)
	}
	// CHANGE CODE ABOVE THIS LINE

	var err error
	for i := 0; i < attempts; i++ {
		attemptCtx, cancel := perAttempt(ctx)

		err = attempt(attemptCtx)
		cancel()

		if err == nil {
			return nil
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}

	return err
}
