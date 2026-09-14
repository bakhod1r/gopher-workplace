// Package fanoutcancel — Gopher Workplace challenge.
package fanoutcancel

import "sync/atomic"

// Bus broadcasts config updates to every subscriber. Subscribers are
// independent dashboards and sidecars; one of them being wedged — paused in a
// debugger, blocked on its own I/O, or simply gone — must not stop the others
// from seeing the update.
//
// Each subscriber has a small buffer. A subscriber whose buffer is full is
// lagging beyond what the bus promises to hold: its update is dropped and
// counted, and the broadcast moves on.
type Bus struct {
	subs    []chan int
	dropped atomic.Int64
}

// NewBus returns a bus with n subscribers, each buffering depth updates.
func NewBus(n, depth int) *Bus {
	b := &Bus{subs: make([]chan int, n)}
	for i := range b.subs {
		b.subs[i] = make(chan int, depth)
	}
	return b
}

// Sub returns subscriber i's stream.
func (b *Bus) Sub(i int) <-chan int { return b.subs[i] }

// Dropped reports how many updates were dropped for lagging subscribers.
func (b *Bus) Dropped() int64 { return b.dropped.Load() }

// Publish delivers v to every subscriber with room, drops it for the rest, and
// returns without waiting for anyone.
//
// Examples:
//
//	b := NewBus(3, 1); b.Publish(7)  => every subscriber holds 7
func (b *Bus) Publish(v int) {
	for _, sub := range b.subs {
		// CHANGE CODE BELOW THIS LINE
		sub <- v
		// CHANGE CODE ABOVE THIS LINE
	}
}

// Close ends every subscriber's stream.
func (b *Bus) Close() {
	for _, sub := range b.subs {
		close(sub)
	}
}
