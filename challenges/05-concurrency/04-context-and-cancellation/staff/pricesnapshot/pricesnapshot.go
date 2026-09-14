// Package pricesnapshot — Gopher Workplace challenge.
package pricesnapshot

import "context"

// Snapshot is one quote from the pricing engine.
type Snapshot struct {
	Price  int
	Source string
}

// Quote asks the pricing engine for a snapshot, giving up when the caller does.
// The pricing goroutine writes its snapshot without any synchronisation of its
// own: the close of its done channel is what publishes the write, so nothing
// may read the snapshot on a path that has not observed that close.
//
// Examples:
//
//	Quote(ctx, priced)            => Snapshot{42, "engine"}, nil
//	Quote(cancelledCtx, priced)   => Snapshot{}, context.Canceled
func Quote(ctx context.Context, price func() Snapshot) (Snapshot, error) {
	var snap Snapshot
	done := make(chan struct{})

	go func() {
		snap = price()
		close(done)
	}()

	select {
	case <-done:
		return snap, nil
	case <-ctx.Done():
		// CHANGE CODE BELOW THIS LINE
		return snap, ctx.Err()
		// CHANGE CODE ABOVE THIS LINE
	}
}
