# Retrying Long After Nobody Is Waiting

## Intuition

Retry loops spend almost all of their time between attempts, not inside them. That gap is a blind spot: the context can be cancelled the instant an attempt fails, and a loop that only ever consults the context *through the renderer* will wait, retry, and wait again — burning the exact resource the retry was rationing.

## Approach

1. Check `ctx.Err()` after a failed attempt, before waiting for the next backoff tick.
2. On a non-nil error, return `"", ctx.Err()` immediately — no further attempt.
3. Otherwise wait for the tick and continue to the next attempt.
4. Return the last error when the attempts are exhausted.

## Solution

```go
// Package statementexport — Gopher Workplace challenge.
package statementexport

import "context"

// Render builds the monthly statement document.
type Render func(ctx context.Context) (string, error)

// GenerateStatement renders a monthly statement, retrying a flaky renderer up
// to attempts times and waiting for a backoff tick between tries. The wait
// between attempts is the longest thing this function does, so it is exactly
// where an abandoned request has to be noticed.
//
// It returns the document on success, ctx.Err() if the request ends between
// attempts, or the final attempt's error.
//
// Examples:
//
//	GenerateStatement(ctx, 3, ticks, renderer that works)      => the document, nil
//	GenerateStatement(ctx, 3, ticks, renderer failing twice)   => the document, nil (3 attempts)
//	GenerateStatement(cancelled ctx, 3, ticks, failing)        => "", context.Canceled (1 attempt)
func GenerateStatement(ctx context.Context, attempts int, backoff <-chan struct{}, render Render) (string, error) {
	var lastErr error

	for i := 0; i < attempts; i++ {
		doc, err := render(ctx)
		if err == nil {
			return doc, nil
		}
		lastErr = err

		if err := ctx.Err(); err != nil {
			return "", err
		}
		<-backoff
	}
	return "", lastErr
}
```

## Walkthrough

- `abandoned_between_attempts` runs one attempt; the renderer fails after cancelling the request.
- The loop reaches the backoff. With the defect it takes the always-ready tick and retries, so the renderer is called three times and the caller waits for work it will never read.
- With the check in place, the loop sees `context.Canceled` after the first failure and returns at once — one attempt, and the error the caller deserves.
- `request_already_abandoned` covers the other end: the renderer's own check stops attempt one, and the loop must not start attempt two.

## Pitfalls

- The defect: nothing between two attempts looks at the context, so the loop retries for a caller who has gone. Fix: check `ctx.Err()` before waiting for the next tick.
- Relying on the renderer's context check alone — it only runs if you start another attempt.
- A `select` over `ctx.Done()` and the backoff is the fuller fix, but it picks randomly when both are ready; check the context first when the caller's exit must win.
- `time.Sleep` as the backoff, which cannot be interrupted at all.
- Returning `lastErr` after a cancellation, hiding the fact that the caller left.
