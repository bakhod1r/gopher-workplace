// Package peaktracker — Gopher Workplace challenge.
package peaktracker

import "sync/atomic"

// Peak records the highest concurrent-connection count the server has seen. The
// capacity plan is built from this number, so a peak that reads low is a plan
// that under-provisions the fleet — and the reading is only ever taken from
// many goroutines at once, which is exactly when it matters.
type Peak struct {
	max atomic.Int64
}

// Observe records one sample.
//
// Examples:
//
//	p.Observe(3); p.Observe(1); p.Max()  => 3
func (p *Peak) Observe(v int64) {
	// CHANGE CODE BELOW THIS LINE
	if v > p.max.Load() {
		p.max.Store(v)
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Max reports the highest sample observed so far.
func (p *Peak) Max() int64 { return p.max.Load() }
