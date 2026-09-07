// Package tokenbucket — Gopher Workplace challenge.
package tokenbucket

import "sync"

// Bucket is the token-bucket rate limiter guarding one API tenant. Every
// admitted request costs tokens; tokens are refilled by the caller's logical
// clock, which the gateway advances once per scheduler tick. Keeping time an
// argument rather than reading a wall clock makes the limiter testable and
// keeps the whole decision inside one critical section.
type Bucket struct {
	mu       sync.Mutex
	tokens   int64
	capacity int64
	perTick  int64
	lastTick int64
}

// NewBucket returns a full Bucket holding capacity tokens and refilling
// perTick tokens per elapsed tick. A capacity of zero or less collapses to
// one; a negative refill rate collapses to zero.
//
// Examples:
//
//	NewBucket(10, 2).Tokens() => 10
//	NewBucket(0, 2).Tokens()  => 1
func NewBucket(capacity, perTick int64) *Bucket {
	if capacity <= 0 {
		capacity = 1
	}
	if perTick < 0 {
		perTick = 0
	}
	return &Bucket{tokens: capacity, capacity: capacity, perTick: perTick}
}

// Allow refills the bucket for the ticks elapsed since the last call, then
// takes cost tokens and reports whether the request is admitted. A cost that
// is not positive is rejected without touching the bucket, and a nowTick that
// has gone backwards never refills.
//
// Examples:
//
//	b := NewBucket(10, 2); b.Allow(3, 0)                => true
//	b := NewBucket(10, 2); b.Allow(11, 0)               => false
//	b := NewBucket(10, 2); b.Allow(10, 0); b.Allow(1, 1) => true
func (b *Bucket) Allow(cost, nowTick int64) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Tokens returns the tokens left as of the last Allow call; it does not
// refill.
func (b *Bucket) Tokens() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens
}

// Capacity returns the bucket's ceiling.
func (b *Bucket) Capacity() int64 {
	return b.capacity
}
