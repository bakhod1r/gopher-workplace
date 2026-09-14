// Package tokenbucket — Gopher Workplace challenge.
package tokenbucket

import "sync"

// Bucket is a token bucket safe for concurrent use.
type Bucket struct {
	mu     sync.Mutex
	tokens float64
	burst  float64
	rate   float64 // tokens per second
	last   int64   // nanoseconds
}

// New returns a full bucket refilling at rate tokens per second.
func New(rate, burst float64) *Bucket {
	return &Bucket{tokens: burst, burst: burst, rate: rate}
}

// Allow reports whether one token is available at time now, in
// nanoseconds, and consumes it if so.
//
// Tokens accrue at rate per second up to burst. Time only moves forward: a
// now earlier than the last call adds nothing.
//
// Examples:
//
//	b := New(1, 1); b.Allow(0) => true; b.Allow(0) => false
func (b *Bucket) Allow(now int64) bool {
	panic("not implemented")
}
