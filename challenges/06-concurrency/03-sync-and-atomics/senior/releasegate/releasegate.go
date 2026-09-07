// Package releasegate — Gopher Workplace challenge.
package releasegate

import (
	"sync"
	"sync/atomic"
)

// Gate holds every deploy worker at the release barrier until the rollout
// controller flips the switch. Once released, the gate stays released: late
// arrivals walk straight through.
type Gate struct {
	mu       sync.Mutex
	cond     *sync.Cond
	released bool
	passed   atomic.Int64
	waiting  atomic.Int64
}

// NewGate returns a closed gate.
func NewGate() *Gate {
	g := &Gate{}
	g.cond = sync.NewCond(&g.mu)
	return g
}

// Wait blocks until the gate is released.
//
// Examples:
//
//	g.Release(); g.Wait()  => returns immediately
func (g *Gate) Wait() {
	g.mu.Lock()
	g.waiting.Add(1)
	for !g.released {
		g.cond.Wait()
	}
	g.waiting.Add(-1)
	g.mu.Unlock()
	g.passed.Add(1)
}

// Release opens the gate for good. Every worker parked at the barrier is let
// through — a rollout releases the whole fleet, not one pod.
//
// Examples:
//
//	g.Release(); g.Released()  => true
func (g *Gate) Release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.released = true
	// CHANGE CODE BELOW THIS LINE
	g.cond.Signal()
	// CHANGE CODE ABOVE THIS LINE
}

// Released reports whether the gate has been opened.
func (g *Gate) Released() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.released
}

// Passed reports how many workers have gone through the gate.
func (g *Gate) Passed() int64 { return g.passed.Load() }

// Waiting reports how many workers are parked at the barrier.
func (g *Gate) Waiting() int64 { return g.waiting.Load() }
