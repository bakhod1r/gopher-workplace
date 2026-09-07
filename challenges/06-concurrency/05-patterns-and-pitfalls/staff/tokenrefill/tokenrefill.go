// Package tokenrefill — Gopher Workplace challenge.
package tokenrefill

import (
	"sync"
	"time"
)

// Bucket is the per-tenant rate limiter: capacity tokens of burst, refilled at
// rate tokens per second. The numbers are contractual — they are what the
// tenant bought — and a bucket that hands out more than it should is capacity
// the platform is giving away to whoever hammers it hardest.
type Bucket struct {
	capacity float64
	rate     float64

	// Now is the clock, so tests can drive time exactly.
	Now func() time.Time

	mu     sync.Mutex
	tokens float64
	last   time.Time
}

// NewBucket returns a full bucket.
func NewBucket(capacity, ratePerSecond float64, now func() time.Time) *Bucket {
	return &Bucket{
		capacity: capacity,
		rate:     ratePerSecond,
		Now:      now,
		tokens:   capacity,
		last:     now(),
	}
}

// Allow reports whether one request may proceed, spending a token if so.
//
// Examples:
//
//	capacity 10, rate 100/s: 10 immediate requests pass, the 11th does not
//	after 50ms, 5 more tokens have accrued
func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := b.Now()

	// CHANGE CODE BELOW THIS LINE
	if now.After(b.last) {
		b.tokens = b.capacity
	}
	// CHANGE CODE ABOVE THIS LINE

	b.last = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Tokens reports the tokens currently available.
func (b *Bucket) Tokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens
}
