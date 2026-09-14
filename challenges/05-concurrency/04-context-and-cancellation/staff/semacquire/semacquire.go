// Package semacquire — Gopher Workplace challenge.
package semacquire

import "context"

// Gate admits a bounded number of requests into the export job at once. Under a
// burst the queue in front of it grows, and the requests waiting there are the
// ones most likely to be abandoned: their clients time out, retry, and queue
// again.
//
// So waiting for a slot must be cancellable. A request that gives up has to stop
// occupying the queue, or the gate spends the recovery serving work nobody is
// waiting for.
type Gate struct {
	slots chan struct{}
}

// NewGate returns a gate admitting at most limit requests at once.
func NewGate(limit int) *Gate {
	return &Gate{slots: make(chan struct{}, limit)}
}

// Acquire takes a slot, waiting until one is free or ctx ends.
//
// Examples:
//
//	g.Acquire(ctx)                    => nil, holding a slot
//	cancel() while queued             => context.Canceled, holding nothing
func (g *Gate) Acquire(ctx context.Context) error {
	// CHANGE CODE BELOW THIS LINE
	g.slots <- struct{}{}

	return ctx.Err()
	// CHANGE CODE ABOVE THIS LINE
}

// Release hands a slot back.
func (g *Gate) Release() { <-g.slots }

// Held reports how many slots are currently taken.
func (g *Gate) Held() int { return len(g.slots) }
