// Package pipelinegate — Gopher Workplace challenge.
package pipelinegate

import (
	"sync"
	"sync/atomic"
)

// Gate is the admission control in front of the ingest pipeline. A worker may
// enter only while the gate is un-paused and there is at least one credit
// left; the scheduler grants credits in bursts and pauses the gate whenever
// the downstream cluster is in maintenance.
type Gate struct {
	mu      sync.Mutex
	cond    *sync.Cond
	credits int
	paused  bool
	waiting atomic.Int64
}

// NewGate returns an un-paused gate with no credits.
func NewGate() *Gate {
	g := &Gate{}
	g.cond = sync.NewCond(&g.mu)
	return g
}

// Acquire blocks until the gate is open and a credit is available, then spends
// one credit and returns the number of credits left. The returned count is
// never negative: a worker is admitted only against a credit that exists.
//
// Examples:
//
//	g.Grant(2); g.Acquire()  => 1
//	g.Grant(1); g.Acquire()  => 0
func (g *Gate) Acquire() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.waiting.Add(1)
	// CHANGE CODE BELOW THIS LINE
	if g.paused || g.credits == 0 {
		g.cond.Wait()
	}
	// CHANGE CODE ABOVE THIS LINE
	g.waiting.Add(-1)
	g.credits--
	return g.credits
}

// Grant adds credits and wakes every waiting worker.
func (g *Gate) Grant(n int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.credits += n
	g.cond.Broadcast()
}

// Pause closes the gate for maintenance.
func (g *Gate) Pause() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.paused = true
	g.cond.Broadcast()
}

// Resume re-opens the gate. It broadcasts because the pause flag changed —
// whether any worker can actually proceed depends on the credits.
func (g *Gate) Resume() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.paused = false
	g.cond.Broadcast()
}

// Credits reports the credits currently available.
func (g *Gate) Credits() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.credits
}

// Waiting reports how many workers are parked in Acquire.
func (g *Gate) Waiting() int64 {
	return g.waiting.Load()
}
