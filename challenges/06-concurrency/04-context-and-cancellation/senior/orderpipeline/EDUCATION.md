# The Run Context That Ended at Stage One

## Intuition

`cancel` is not a per-use release: it is the end of the context, and everything derived from it dies at the same moment. Calling it after a stage finishes reads like tidy resource handling and actually kills the pipeline — the very next stage starts on a context that is already over.

## Approach

1. Derive the run context once with `context.WithCancel(ctx)`.
2. Keep the single `defer cancel()`: it fires when `RunPipeline` returns, on every path.
3. Do not cancel inside the loop; the run is not over until the loop is.
4. Return the stage count and the first error.

## Solution

```go
// Package orderpipeline — Gopher Workplace challenge.
package orderpipeline

import "context"

// Stage is one stage of order fulfilment: reserve stock, charge the card,
// book the courier, send the confirmation.
type Stage func(ctx context.Context) error

// RunPipeline runs the fulfilment stages in order under one run context. The
// run context covers the *whole* pipeline: it is what a cancelled order uses to
// stop every stage still to come, so it may only end once the pipeline itself
// is over.
//
// It returns the number of stages completed and the first stage error.
//
// Examples:
//
//	RunPipeline(ctx, 4 stages)                 => 4, nil
//	RunPipeline(ctx, stage 2 fails)            => 1, errCardDeclined
//	RunPipeline(cancelled ctx, 4 stages)       => 0, context.Canceled
func RunPipeline(ctx context.Context, stages []Stage) (int, error) {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := 0
	for _, stage := range stages {
		if err := stage(runCtx); err != nil {
			return done, err
		}
		done++
		// the run context belongs to the whole pipeline; the deferred
		// cancel ends it when the pipeline is over.
	}
	return done, nil
}
```

## Walkthrough

- `whole_pipeline` runs stage 0, which succeeds — and then the defect cancels the run context.
- Stage 1 checks `ctx.Err()` first, sees `context.Canceled`, and returns it, so the pipeline reports `1, context.Canceled` after two calls.
- Removing the in-loop `cancel()` leaves the run context live for all four stages, and the deferred call releases it on the way out.
- `order_cancelled` still works through the parent: the cancellation is inherited, so stage 0 stops immediately.

## Pitfalls

- The defect: `cancel()` inside the loop ends the run context after the first stage. Fix: remove it and let the deferred cancel end the run.
- Cancelling before reading a result that is still streaming from that context.
- Deriving a fresh context per stage "to be safe", which loses the single cancellation point the design relies on.
- Dropping the `defer cancel()` as well, which trades an early cancel for a leak.
