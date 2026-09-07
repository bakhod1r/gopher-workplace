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
	// CHANGE CODE BELOW THIS LINE
	defer cancel()
	// CHANGE CODE ABOVE THIS LINE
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
