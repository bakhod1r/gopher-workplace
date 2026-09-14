# Webhook Retry Budget

## Intuition

A retry loop is a small state machine with two exits: success, and budget exhausted. Cancellation is a third, and it has to be written down — nothing checks the context on your behalf. Passing `ctx` into `deliver` is not the same as respecting it: a subscriber that returns a plain 500 without looking at the context leaves the loop free to try again, and again, fifty times.

That is retry amplification. The caller has gone; the subscriber is being hammered on behalf of a request nobody will read.

## Approach

1. At the top of each iteration, check `ctx.Err()`.
2. If it is non-nil, return the attempts actually used — `attempt - 1` — together with that error, so the caller can tell "cancelled after two tries" from "failed three times".
3. Leave the success and exhaustion paths untouched.

## Solution

```go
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
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return attempt - 1, err
		}
		lastErr = deliver(ctx, endpoint)
		if lastErr == nil {
			return attempt, nil
		}
	}

	return attempts, lastErr
}
```

## Walkthrough

- Every table case passes in both versions. `already_cancelled` is handled by the guard at the top of the function, and the others never cancel — which is exactly why a happy-path suite ships this bug.
- `TestDeliverWithRetryStopsWhenCancelled` cancels from inside the third delivery, with a budget of fifty. The broken loop notices nothing and burns all fifty attempts; the fixed loop checks the context at the top of attempt four, returns `3, context.Canceled`, and the call counter stops at three.
- Returning `attempt - 1` matters: the caller's metric for "attempts spent" must not count an attempt that never happened.

## Pitfalls

- Checking the context only after a failed delivery: cancellation between a success and the return is fine, but the check then sits on the error path only and is easy to lose in a refactor.
- Returning `lastErr` instead of `ctx.Err()`: the caller sees a subscriber error and retries the whole operation, when the truth is that *they* cancelled it.
- Relying on `deliver` to notice the context: third-party transports often do not, and the loop must be correct regardless.
- Adding a backoff sleep instead of a context check: it slows the amplification down without stopping it.
