# A Flush That Must Outlive Shutdown

## Intuition

Cancellation propagates to every descendant, and normally that is the point. Shutdown flips it: the cancelled server context is the *trigger* for the flush, so deriving the flush context from it means the work is dead before it starts. `context.WithoutCancel` keeps the values and drops the cancellation, and a fresh timeout puts a bound back on.

## Approach

1. Detach from the parent's cancellation with `context.WithoutCancel(ctx)`, keeping its values.
2. Wrap that in `context.WithTimeout(..., grace)` so the drain is still bounded.
3. `defer cancel()` to release the grace timer.
4. Call the flush and return its error unchanged.

## Solution

```go
// Package shutdowndrain — Gopher Workplace challenge.
package shutdowndrain

import (
	"context"
	"time"
)

// Flush writes whatever is still buffered to durable storage.
type Flush func(ctx context.Context) error

// DrainOnShutdown runs the final flush after SIGTERM. By the time it is called
// the server context is already cancelled — that is what stopped the request
// handlers. The flush is the opposite case: it exists precisely *because*
// shutdown started, so it needs a working context with its own grace budget,
// while still inheriting the request-scoped values on the server context.
//
// Examples:
//
//	DrainOnShutdown(cancelled ctx, 5s, flush) => nil, flush ran with a live context
//	DrainOnShutdown(cancelled ctx, 5s, failing flush) => errDiskFull
//	DrainOnShutdown(cancelled ctx, 0, flush honouring its context) => context.DeadlineExceeded
func DrainOnShutdown(ctx context.Context, grace time.Duration, flush Flush) error {
	flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	return flush(flushCtx)
}
```

## Walkthrough

- `after_sigterm` cancels the server context before calling the drain, exactly as the signal handler does.
- With the defect, `flushCtx` inherits that cancellation: the flush sees `ctx.Err() == context.Canceled` and reports it, so the buffer is dropped.
- With `WithoutCancel`, the flush sees a live context, a deadline from `grace`, and `node-7` still in its values.
- `grace_exhausted` shows the bound is real: a zero budget means the detached context is already past its deadline.

## Pitfalls

- The defect: `WithTimeout(ctx, grace)` inherits the shutdown cancellation, so the flush never runs. Fix: `WithTimeout(context.WithoutCancel(ctx), grace)`.
- Using `context.Background()` instead — it detaches, but throws away the values the flush needs.
- Detaching without a deadline, turning a graceful shutdown into a hang.
- Detaching request-scoped work "so it does not get cancelled" — that is a leak, not a drain.
