// Package retrybudget — Gopher Workplace challenge.
package retrybudget

import "context"

// DeliverWithRetry pushes one webhook to a subscriber, retrying a failing
// delivery up to attempts times, and returns how many attempts it used.
//
// The retry budget is generous because subscribers are flaky. That makes
// cancellation the important half of the contract: once the caller's context
// is finished the loop must stop, rather than spending the rest of the budget
// on a request whose result nobody will read.
//
// Examples:
//
//	DeliverWithRetry(live ctx, "ok-a", 3, deliver)   => 1, nil
//	DeliverWithRetry(live ctx, "dead-a", 3, deliver) => 3, errDeliver
//	DeliverWithRetry(cancelled ctx, "ok-a", 3, d)    => 0, context.Canceled
func DeliverWithRetry(ctx context.Context, endpoint string, attempts int, deliver func(context.Context, string) error) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if attempts < 1 {
		attempts = 1
	}

	var lastErr error
	// CHANGE CODE BELOW THIS LINE
	for attempt := 1; attempt <= attempts; attempt++ {
		lastErr = deliver(ctx, endpoint)
		if lastErr == nil {
			return attempt, nil
		}
	}
	// CHANGE CODE ABOVE THIS LINE

	return attempts, lastErr
}
