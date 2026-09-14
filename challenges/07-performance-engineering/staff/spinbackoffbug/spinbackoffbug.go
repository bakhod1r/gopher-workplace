// Package spinbackoffbug — Gopher Workplace challenge.
package spinbackoffbug

import (
	"runtime"
	"sync/atomic"
)

// yieldEvery is how many spins a waiter may burn before it must give the
// processor back to the scheduler.
const yieldEvery = 16

// Gate is a one-shot readiness flag that waiters spin on. It records how many
// spin iterations the waiters burned, so a hot wait loop is observable rather
// than merely expensive.
type Gate struct {
	ready atomic.Bool
	spins atomic.Int64
}

// NewGate returns a closed gate with an empty spin budget.
//
// Examples:
//
//	NewGate().Ready() => false
func NewGate() *Gate { return &Gate{} }

// Backoff performs the polite part of one spin iteration: on every yieldEvery
// spins it hands the processor back so another goroutine can make progress.
//
// Examples:
//
//	Backoff(16) => yields the processor
//	Backoff(3)  => returns immediately
func Backoff(spin int64) {
	if spin%yieldEvery == 0 {
		runtime.Gosched()
	}
}

// Open marks the gate ready. Every waiter observes it on its next spin.
//
// Examples:
//
//	g := NewGate(); g.Open(); g.Ready() => true
func (g *Gate) Open() { g.ready.Store(true) }

// Ready reports whether the gate has been opened.
func (g *Gate) Ready() bool { return g.ready.Load() }

// Await spins until the gate is open and returns the number of spin
// iterations this call burned. A waiter that never releases the processor can
// starve the goroutine that would open the gate, so the count is the thing
// worth watching.
//
// Examples:
//
//	g := NewGate(); g.Open(); g.Await() => 0
//	g := NewGate(); go g.Open(); g.Await() => a small number of spins
func (g *Gate) Await() int64 {
	var spins int64
	for !g.ready.Load() {
		spins++
		// CHANGE CODE BELOW THIS LINE
		_ = spins
		// CHANGE CODE ABOVE THIS LINE
	}
	g.spins.Add(spins)
	return spins
}

// Spins reports the total spin iterations every completed Await has burned on
// this gate.
func (g *Gate) Spins() int64 { return g.spins.Load() }
