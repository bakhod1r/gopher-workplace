# An Interrupted Drain Is Not a Finished One

## Intuition

"Stopped early" and "finished" are different outcomes with the same shape: a count and a nil error. Swallowing `ctx.Err()` at the cancellation branch makes an interrupted drain indistinguishable from a complete one, and every caller that trusts the error silently loses the remaining work.

## Approach

1. Poll `ctx.Done()` non-blockingly at the top of each iteration.
2. When it is closed, return the count so far together with `ctx.Err()`.
3. Otherwise handle the message, returning the handler's error unchanged on failure.
4. Only a loop that runs out of messages returns a nil error.

## Solution

```go
// Package queuedrain — Gopher Workplace challenge.
package queuedrain

import "context"

// Handle processes one message from the partition.
type Handle func(ctx context.Context, msg string) error

// DrainBatch works through one fetched batch of queue messages. The supervisor
// commits the offset for the messages this call reports as done, so the second
// return value is not decoration: a nil error means "the batch finished", and a
// rebalance interrupting the drain must never look like that.
//
// Examples:
//
//	DrainBatch(ctx, 5 msgs, ok handler)              => 5, nil
//	DrainBatch(revoked ctx, 5 msgs, ok handler)      => 0, context.Canceled
//	DrainBatch(ctx, 5 msgs, rebalance during msg-2)  => 3, context.Canceled
func DrainBatch(ctx context.Context, msgs []string, handle Handle) (int, error) {
	done := 0
	for _, msg := range msgs {
		select {
		case <-ctx.Done():
			return done, ctx.Err()
		default:
		}
		if err := handle(ctx, msg); err != nil {
			return done, err
		}
		done++
	}
	return done, nil
}
```

## Walkthrough

- `rebalance_mid_batch` handles msg-0 and msg-1, then the coordinator revokes the partition while msg-2 is in the handler.
- That message still completes, so `done` is 3.
- The next iteration sees `Done` closed. The defect returns `3, nil`, and the supervisor commits offsets through msg-4 — two messages nobody processed.
- Returning `3, ctx.Err()` gives `3, context.Canceled`, and the next owner replays msg-3 and msg-4.

## Pitfalls

- The defect: the cancellation branch returns `done, nil`, reporting an interrupted drain as complete. Fix: return `done, ctx.Err()`.
- Returning a home-made `errStopped` instead — callers checking `errors.Is(err, context.Canceled)` then miss it.
- Returning `0` on cancellation, so already-processed messages are handled twice.
- Reading `ctx.Err()` after some other call may have reset your local error variable.
