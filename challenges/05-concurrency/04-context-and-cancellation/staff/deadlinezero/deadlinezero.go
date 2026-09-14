// Package deadlinezero — Gopher Workplace challenge.
package deadlinezero

import (
	"context"
	"time"
)

// Fallback is the budget used when the caller set no deadline at all.
const Fallback = 30 * time.Second

// Budget reports how long the work started under ctx may take.
//
// Most callers arrive with a deadline and the answer is what is left of it. Some
// do not: batch jobs, admin tools and the local test harness all call in with a
// plain background context, and they must get the fallback budget rather than
// being refused.
//
// A context that is already out of time reports zero.
//
// Examples:
//
//	ctx with 5s left        => about 5s
//	context.Background()    => Fallback
//	expired ctx             => 0
func Budget(ctx context.Context) time.Duration {
	// CHANGE CODE BELOW THIS LINE
	deadline, _ := ctx.Deadline()

	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0
	}
	return remaining
	// CHANGE CODE ABOVE THIS LINE
}
