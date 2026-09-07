// Package shutdownbarrier — Gopher Workplace challenge.
package shutdownbarrier

import "sync"

// Barrier holds every worker at the start line until the fleet is ready, and
// releases them all at once. It is used twice: once at start-up, and once for
// the shutdown signal every worker watches.
//
// "All at once" is the contract. A barrier that releases one worker and leaves
// the rest waiting is not slow — it is a shutdown that never finishes, because
// the process waits for workers that were never told to stop.
type Barrier struct {
	gate chan struct{}
	once sync.Once
}

// NewBarrier returns a closed barrier.
func NewBarrier() *Barrier {
	return &Barrier{gate: make(chan struct{})}
}

// Wait blocks until the barrier is released.
func (b *Barrier) Wait() { <-b.gate }

// Release lets every waiting worker — and every worker that arrives later —
// through. It is safe to call more than once.
//
// Examples:
//
//	1000 workers waiting; Release()  => all 1000 proceed
func (b *Barrier) Release() {
	b.once.Do(func() {
		// CHANGE CODE BELOW THIS LINE
		b.gate <- struct{}{}
		// CHANGE CODE ABOVE THIS LINE
	})
}
