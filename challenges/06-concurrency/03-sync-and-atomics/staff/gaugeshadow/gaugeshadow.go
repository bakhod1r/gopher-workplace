// Package gaugeshadow — Gopher Workplace challenge.
package gaugeshadow

import "sync/atomic"

// Gauge is a lock-free gauge for a hot runtime metric — queue depth, in-flight
// requests, bytes buffered. The writer is whichever goroutine changed the
// value; the scrape endpoint reads it from another goroutine every few
// seconds, and the admission controller reads it on the request path.
type Gauge struct {
	value int64
}

// Set replaces the gauge value.
func (g *Gauge) Set(v int64) {
	atomic.StoreInt64(&g.value, v)
}

// Add adds delta to the gauge and returns the new value.
func (g *Gauge) Add(delta int64) int64 {
	return atomic.AddInt64(&g.value, delta)
}

// Get returns the current gauge value.
//
// Examples:
//
//	zero value      => 0
//	Set(7); Get()   => 7
//	Add(3); Get()   => 10
func (g *Gauge) Get() int64 {
	// CHANGE CODE BELOW THIS LINE
	return g.value
	// CHANGE CODE ABOVE THIS LINE
}
