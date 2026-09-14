// Package spinflag — Gopher Workplace challenge.
package spinflag

import "runtime"

// Readiness is the startup barrier every serving goroutine spins on before it
// begins accepting traffic. One goroutine marks the process ready; the rest
// wait. Spinning is deliberate: readiness is marked once, microseconds after
// the workers start, and a channel receive per worker was measurably slower.
type Readiness struct {
	// CHANGE CODE BELOW THIS LINE
	ready bool
}

// Mark declares the process ready. It is called once.
func (r *Readiness) Mark() {
	r.ready = true
}

// IsReady reports whether the process has been marked ready.
func (r *Readiness) IsReady() bool {
	return r.ready
}

// CHANGE CODE ABOVE THIS LINE

// Await blocks until the process is marked ready.
//
// Examples:
//
//	Mark(); Await()   => returns immediately
//	Await() then Mark => returns once Mark runs
func (r *Readiness) Await() {
	for !r.IsReady() {
		runtime.Gosched()
	}
}
