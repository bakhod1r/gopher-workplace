// Package backpressuregate — Gopher Workplace challenge.
package backpressuregate

import "sync"

// Gate applies backpressure to an ingestion pipeline using two watermarks.
// When the in-flight depth reaches the high watermark the gate shuts and
// producers block; it does not reopen at the first completion, but only once
// the depth has fallen back to the low watermark. That hysteresis stops the
// pipeline from flapping between "full" and "one slot free" thousands of times
// a second, which is what a plain semaphore does under sustained overload.
type Gate struct {
	mu     sync.Mutex
	cond   *sync.Cond
	depth  int
	peak   int
	high   int
	low    int
	shut   bool
	closed bool
}

// NewGate returns a Gate with the given watermarks. A high watermark below 1
// collapses to 1; a low watermark is clamped into 0..high.
//
// Examples:
//
//	NewGate(4, 2).Depth()  => 0
//	NewGate(0, 5).High()   => 1
func NewGate(high, low int) *Gate {
	// TODO(candidate): build the Gate and attach the Cond to its mutex.
	panic("not implemented")
}

// Admit takes a slot, blocking while the gate is shut. It reports false
// immediately once the gate is closed for shutdown.
//
// Examples:
//
//	g := NewGate(4, 2); g.Admit()            => true
//	g := NewGate(4, 2); g.Close(); g.Admit() => false
func (g *Gate) Admit() bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Release gives a slot back. Once the depth has drained to the low watermark
// the gate reopens and every waiting producer is woken.
//
// Examples:
//
//	g := NewGate(2, 1); g.Admit(); g.Release(); g.Depth() => 0
func (g *Gate) Release() {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Close shuts the gate down and wakes every blocked producer. Closing twice is
// harmless.
//
// Examples:
//
//	g := NewGate(4, 2); g.Close(); g.Close(); g.Admit() => false
func (g *Gate) Close() {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Depth returns the number of slots currently held.
func (g *Gate) Depth() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.depth
}

// Peak returns the highest depth ever reached.
func (g *Gate) Peak() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.peak
}

// High returns the high watermark.
func (g *Gate) High() int { return g.high }

// Low returns the low watermark.
func (g *Gate) Low() int { return g.low }
