# Backoff That Can Be Cancelled

## Intuition

A retry loop spends most of its life asleep, so the sleep is where cancellation matters most. `time.Sleep(8 * time.Second)` is eight seconds during which the goroutine cannot be told anything — not that the process is shutting down, not that the request budget is spent, not that the caller left. Every one of those eight seconds is added to your graceful-shutdown time and to your tail latency.

The fix is that waiting is an operation *on the context*, exactly like the publish itself. And once the wait can fail, its failure carries information: a backoff that ends early means the world changed, so the loop stops rather than making another doomed attempt.

## Approach

1. Track `made` (attempts actually performed) and `wait` (starting at `base`).
2. Loop `i` from 0 to `attempts`: guard with `ctx.Err()`, returning `(made, err)`.
3. `publish(ctx)`; `made++`; return `(made, nil)` on success.
4. If this was the last attempt, break out and return `(made, last)`.
5. `sleep(ctx, wait)`; return `(made, err)` if it fails; otherwise `wait *= 2`.

## Solution

```go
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
	var last error
	made := 0
	wait := base

	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return made, err
		}

		last = publish(ctx)
		made++
		if last == nil {
			return made, nil
		}

		if i == attempts-1 {
			break
		}

		if err := sleep(ctx, wait); err != nil {
			return made, err
		}
		wait *= 2
	}

	return made, last
}
```

## Walkthrough

- **Accepted on the third try.** Two rejections, two waits of 1s and 2s, then success. The test asserts the *sequence* of requested durations, which pins the doubling exactly — and not a single real second elapses, because the clock is injected.
- **Attempts exhausted.** Three publishes and only two waits: the loop breaks before the wait that would follow the last attempt. That final sleep would delay the caller's error by four seconds and buy nothing.
- **Single attempt.** No wait at all, which is the same rule seen from the other end.
- **Shutdown during backoff.** The publish fails and trips the shutdown, so the injected sleep returns `ctx.Err()` and the loop stops after one attempt. Reporting `(1, context.Canceled)` tells the caller both what happened and how far it got — the record is still in the outbox, and a later run will pick it up.
- **Already stopped, or budget expired.** The top guard returns before the first publish, with zero attempts made.

## Pitfalls

- `time.Sleep(wait)`: uncancellable dead time that shows up directly in shutdown duration and p99 latency.
- `select { case <-time.After(d): case <-ctx.Done(): }` written inline in the loop is correct, but note `time.After` keeps a timer alive until it fires even after the context wins; `time.NewTimer` with a `defer t.Stop()` is the tidy version for hot paths.
- Sleeping after the last attempt — pure added latency on the failure path.
- Returning the loop index as the attempt count. Cancellation can end the loop *between* the publish and the wait, so the count must be tracked separately.
- Treating the wait's `context.Canceled` as retryable and looping again: the very next guard would stop anyway, but only after another wasted publish to a broker nobody is waiting on.
- Doubling before the wait, so the first backoff is `2*base` instead of `base`.
