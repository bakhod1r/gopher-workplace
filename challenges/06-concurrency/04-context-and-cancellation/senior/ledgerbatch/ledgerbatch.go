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
	// CHANGE CODE BELOW THIS LINE
	batchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
	// CHANGE CODE ABOVE THIS LINE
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
