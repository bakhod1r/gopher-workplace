// Package condqueue — Gopher Workplace challenge.
package condqueue

import "sync"

// Booth hands out tickets to waiting workers. Tickets are released in bursts —
// a batch job finishes and returns several at once — and many more workers wait
// than there are tickets, so a release wakes everybody who is waiting.
//
// The invariant: a worker returns from Take only when it holds a ticket, and
// the number of outstanding tickets is never negative.
type Booth struct {
	mu        sync.Mutex
	available int
	released  *sync.Cond
	taken     int
	overdrawn bool
}

// NewBooth returns an empty booth.
func NewBooth() *Booth {
	b := &Booth{}
	b.released = sync.NewCond(&b.mu)
	return b
}

// Release adds n tickets and wakes the waiting workers.
func (b *Booth) Release(n int) {
	b.mu.Lock()
	b.available += n
	b.mu.Unlock()

	b.released.Broadcast()
}

// Taken reports how many tickets have been handed out.
func (b *Booth) Taken() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.taken
}

// Overdrawn reports whether the booth ever handed out a ticket it did not have.
func (b *Booth) Overdrawn() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.overdrawn
}

// Take blocks until a ticket is available and claims it.
//
// Examples:
//
//	b.Release(1); b.Take()  => returns holding the one ticket
func (b *Booth) Take() {
	b.mu.Lock()
	defer b.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	if b.available == 0 {
		b.released.Wait()
	}
	// CHANGE CODE ABOVE THIS LINE

	b.available--
	b.taken++
	if b.available < 0 {
		b.overdrawn = true
	}
}
