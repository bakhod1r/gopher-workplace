// Package stagetimeout — Gopher Workplace challenge.
package stagetimeout

import (
	"context"
	"time"
)

// Process runs do over the items of one batch, giving each item its own budget
// of perItem, and returns one error per item.
//
// perItem is a per-item SLA: an item that takes longer than that is stuck and
// gets cancelled, whatever else the batch is doing. Batches vary from three
// items to fifty thousand, so a budget spent across the whole batch would fail
// the large ones for no reason other than their size.
//
// The caller's context still bounds everything.
//
// Examples:
//
//	1_000 items at 5ms each, perItem = 50ms  => every item succeeds
func Process(ctx context.Context, items []int, perItem time.Duration, do func(ctx context.Context, item int) error) []error {
	errs := make([]error, len(items))

	// CHANGE CODE BELOW THIS LINE
	stageCtx, cancel := context.WithTimeout(ctx, perItem)
	defer cancel()

	for i, item := range items {
		errs[i] = do(stageCtx, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	return errs
}
