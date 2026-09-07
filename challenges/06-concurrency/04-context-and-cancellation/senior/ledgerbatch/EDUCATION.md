# A Per-Batch Budget That Escaped the Run

## Intuition

`context.WithoutCancel` is a real tool with a narrow job: work that must survive the parent ending. Used on a sub-step, it silently cuts the step loose from both of the parent's signals — the deadline and the cancel — and the new timeout replaces a bound that was meant to be an upper limit with one that can run right past it.

## Approach

1. Derive the batch context straight from the run context: `context.WithTimeout(ctx, budget)`.
2. The effective deadline is then the earlier of the run's deadline and the batch budget.
3. `defer cancel()` to release the batch timer.
4. Post the batch and return the client's error unchanged.

## Solution

```go
// Package ledgerbatch — Gopher Workplace challenge.
package ledgerbatch

import (
	"context"
	"time"
)

// PostBatch posts one batch of journal entries to the ledger service.
type PostBatch func(ctx context.Context, batch string) error

// postOne runs a single batch under its own retry budget. The budget shortens
// the caller's deadline for this batch; it must never extend past it, and the
// caller cancelling the run has to reach the ledger client.
func postOne(ctx context.Context, budget time.Duration, batch string, post PostBatch) error {
	batchCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	return post(batchCtx, batch)
}

// PostBatches posts every batch in order and reports how many the ledger
// accepted, stopping at the first failure.
//
// Examples:
//
//	PostBatches(ctx, 3 batches, time.Minute, ok ledger)       => 3, nil
//	PostBatches(expired ctx, 3 batches, time.Minute, ledger)  => 0, context.DeadlineExceeded
//	PostBatches(ctx, 3 batches, time.Minute, ledger down)     => 1, errLedgerRejected
func PostBatches(ctx context.Context, batches []string, perBatch time.Duration, post PostBatch) (int, error) {
	posted := 0
	for _, batch := range batches {
		if err := postOne(ctx, perBatch, batch, post); err != nil {
			return posted, err
		}
		posted++
	}
	return posted, nil
}
```

## Walkthrough

- `run_budget_spent` passes a context whose deadline is already in the past.
- Correctly derived, the batch context is born past its deadline, the ledger client reports `context.DeadlineExceeded`, and the run stops with nothing posted.
- With `WithoutCancel`, the batch context knows nothing about the run: the client sees a live context with an hour of budget and posts happily, so the run returns `3, nil` well after the books closed.
- `run_abandoned_mid_batch` covers the other lost signal — the operator's cancel never reaches the in-flight client.

## Pitfalls

- The defect: `WithTimeout(context.WithoutCancel(ctx), budget)` detaches every batch from the run. Fix: derive from `ctx`.
- `context.Background()` in the same position: the same detachment, plus the values are gone too.
- Believing a longer child timeout can extend a parent deadline — the earlier of the two always wins.
- Detaching to "avoid spurious cancellations", which turns an abandoned run into work nobody can stop.
