// Package drainsignal — Gopher Workplace challenge.
package drainsignal

import (
	"sync"
	"sync/atomic"
)

// Drain tracks in-flight requests during shutdown. Several subsystems wait for
// the drain to complete: the HTTP server, the metrics flusher and the process
// supervisor all block until the last request has finished.
type Drain struct {
	mu       sync.Mutex
	cond     *sync.Cond
	inflight int
	waiting  atomic.Int64
}

// NewDrain returns a drain with nothing in flight.
func NewDrain() *Drain {
	d := &Drain{}
	d.cond = sync.NewCond(&d.mu)
	return d
}

// Begin registers one in-flight request.
func (d *Drain) Begin() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.inflight++
}

// Done retires one in-flight request and, when the last one leaves, releases
// everything waiting on the drain.
//
// Examples:
//
//	d.Begin(); d.Done(); d.Inflight()  => 0
func (d *Drain) Done() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.inflight--
	if d.inflight > 0 {
		return
	}
	// CHANGE CODE BELOW THIS LINE
	d.cond.Signal()
	// CHANGE CODE ABOVE THIS LINE
}

// Wait blocks until no request is in flight.
//
// Examples:
//
//	NewDrain().Wait()  => returns immediately
func (d *Drain) Wait() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.waiting.Add(1)
	for d.inflight > 0 {
		d.cond.Wait()
	}
	d.waiting.Add(-1)
}

// Inflight reports the number of in-flight requests.
func (d *Drain) Inflight() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.inflight
}

// Waiting reports how many subsystems are blocked in Wait.
func (d *Drain) Waiting() int64 { return d.waiting.Load() }
