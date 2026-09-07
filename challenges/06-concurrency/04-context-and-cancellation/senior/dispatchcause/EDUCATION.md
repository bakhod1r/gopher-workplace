# The Window Closed, Not Just the Deadline

## Intuition

Attaching a cause and then returning `ctx.Err()` is a wasted round trip: `Err` only ever knows the two context sentinels, so the reason recorded at the point of the timeout is flattened right back to `deadline exceeded`. `context.Cause` is the accessor that reads it, and it degrades gracefully when there is nothing to read.

## Approach

1. Create the run context with `context.WithTimeoutCause(ctx, window, ErrWindowClosed)` and `defer cancel()`.
2. Use `runCtx.Err() != nil` only to decide *that* the context ended the run.
3. Return `context.Cause(runCtx)` as the reason.
4. Pass through any non-context error from the carrier untouched.

## Solution

```go
// Package dispatchcause — Gopher Workplace challenge.
package dispatchcause

import (
	"context"
	"errors"
	"time"
)

// RunDispatch sends the batch of orders to the carrier.
type RunDispatch func(ctx context.Context) error

// ErrWindowClosed reports that the dispatch window ran out before the carrier
// accepted the batch. It is attached as the *cause* of the window's timeout, so
// the operator sees a business reason instead of a bare deadline error.
var ErrWindowClosed = errors.New("dispatch window closed")

// Dispatch runs one dispatch inside the window budget. The window is created
// with a cause, and whatever ends the run — the window closing, the operator
// cancelling, the carrier failing — must be reported as itself.
//
// Examples:
//
//	Dispatch(ctx, time.Minute, carrier that accepts) => nil
//	Dispatch(ctx, 0, carrier honouring its context)  => ErrWindowClosed
//	Dispatch(cancelled ctx, time.Minute, carrier)    => context.Canceled
func Dispatch(ctx context.Context, window time.Duration, run RunDispatch) error {
	runCtx, cancel := context.WithTimeoutCause(ctx, window, ErrWindowClosed)
	defer cancel()

	err := run(runCtx)
	if err == nil {
		return nil
	}
	if runCtx.Err() != nil {
		return context.Cause(runCtx)
	}
	return err
}
```

## Walkthrough

- `window_closed` runs with a zero window, so `runCtx` is already past its deadline and the carrier returns `context.DeadlineExceeded`.
- The defect returns `runCtx.Err()` — the raw deadline error, exactly what the cause was added to replace.
- `context.Cause(runCtx)` returns `ErrWindowClosed`, and the extra test proves the raw sentinel is no longer in the chain.
- `operator_cancelled` and `shift_deadline_passed` inherit their reasons from the parent, where no cause was set, so `Cause` returns the plain sentinels.

## Pitfalls

- The defect: returning `runCtx.Err()` discards the cause attached to the window. Fix: return `context.Cause(runCtx)`.
- Calling `context.Cause` on a live context — it returns nil, so keep `Err() != nil` as the guard.
- Attaching a cause and also wrapping it manually, leaving two different reasons in one error chain.
- Expecting `Cause` to reach through a parent that recorded no cause; there it simply returns the sentinel.
