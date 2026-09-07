# A Cancel Func Fired in the Wrong Scope

## Intuition

`defer cancel()` is the right reflex in the function that *uses* a context and the wrong one in the function that *builds* it. In a constructor it fires the moment the helper returns, handing the caller a context that is already dead — the deadline is intact, the deadline just no longer matters.

## Approach

1. Derive the context with `context.WithTimeout(parent, budget)`.
2. Do not cancel it in the helper: return `(exportCtx, cancel)` and let the caller decide.
3. `ExportSpans` already owns the lifetime with its own `defer cancel()`.
4. Send each batch under the shared context, stopping at the first error.

## Solution

```go
// Package tracespan — Gopher Workplace challenge.
package tracespan

import (
	"context"
	"errors"
	"time"
)

// SendBatch ships one batch of finished spans to the collector.
type SendBatch func(ctx context.Context, batch string) error

// ErrNoBatches reports an export with nothing to ship.
var ErrNoBatches = errors.New("no span batches to export")

// newExportContext derives the context that covers the whole export: every
// batch in one flush shares it, so a collector outage cancels all of them at
// once. The caller owns the returned cancel func and releases it when the flush
// is over.
func newExportContext(parent context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	exportCtx, cancel := context.WithTimeout(parent, budget)
	// the caller owns cancel; releasing it here would kill the export.
	return exportCtx, cancel
}

// ExportSpans flushes every pending batch under one shared export context and
// returns the number of batches the collector accepted, stopping at the first
// failure.
//
// Examples:
//
//	ExportSpans(ctx, time.Minute, 3 batches, ok collector)   => 3, nil
//	ExportSpans(ctx, time.Minute, nil, ok collector)         => 0, ErrNoBatches
//	ExportSpans(ctx, time.Minute, 3 batches, collector down) => 1, errCollectorDown
func ExportSpans(ctx context.Context, budget time.Duration, batches []string, send SendBatch) (int, error) {
	if len(batches) == 0 {
		return 0, ErrNoBatches
	}
	exportCtx, cancel := newExportContext(ctx, budget)
	defer cancel()

	sent := 0
	for _, batch := range batches {
		if err := send(exportCtx, batch); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}
```

## Walkthrough

- `full_flush` builds the export context, and the defective helper immediately cancels it on return.
- The first `send` therefore sees `ctx.Err() == context.Canceled` and returns it, so the export reports `0, context.Canceled` instead of `3, nil`.
- Removing the helper's `defer cancel()` leaves the context live for the whole loop, and the caller's own `defer cancel()` releases the timer at the end.
- `agent_stopped` and `budget_already_spent` still return context errors — those cancellations are real, and come from the parent.

## Pitfalls

- The defect: `newExportContext` runs `defer cancel()` and returns a context that is already cancelled. Fix: drop the deferred call; the caller cancels.
- Returning only the context and relying on the timeout to clean up — a leak, and no way to end early.
- Wrapping the cancel in the returned context's value bag to "hide" it; ownership becomes untraceable.
- Calling `cancel()` after `wg.Wait()`-style collection but *before* reading the results the workers wrote.
