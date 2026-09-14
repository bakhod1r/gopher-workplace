// Package breakerstate — Gopher Workplace challenge.
package breakerstate

import "sync/atomic"

// State is the position of a circuit breaker's switch.
type State int64

// The three breaker states.
const (
	Closed   State = iota // calls flow through
	Open                  // calls are rejected outright
	HalfOpen              // exactly one probe call is allowed through
)

// Breaker guards calls to a flaky downstream dependency. Every request
// goroutine touches it on the hot path, so the whole state machine lives in
// atomics: no lock is taken, and each transition is a compare-and-swap that
// only the goroutine observing the right starting state wins.
type Breaker struct {
	state     atomic.Int64
	failures  atomic.Int64
	trips     atomic.Int64
	threshold int64
}

// NewBreaker returns a Closed breaker that opens after threshold consecutive
// failures. A threshold of zero or less collapses to one.
//
// Examples:
//
//	NewBreaker(3).State()  => Closed
//	NewBreaker(0).State()  => Closed
func NewBreaker(threshold int64) *Breaker {
	if threshold <= 0 {
		threshold = 1
	}
	return &Breaker{threshold: threshold}
}

// State returns the breaker's current position.
func (b *Breaker) State() State {
	return State(b.state.Load())
}

// Failures returns the consecutive failure count since the last success.
func (b *Breaker) Failures() int64 {
	return b.failures.Load()
}

// Trips returns how many times the breaker moved from Closed to Open. Even
// when a hundred goroutines report failure at once, one burst trips once.
func (b *Breaker) Trips() int64 {
	return b.trips.Load()
}

// Fail records a failed call and returns the resulting state. In Closed, the
// failure count rises and the breaker trips to Open once it reaches the
// threshold — counting the trip exactly once. In HalfOpen, any failure sends
// the breaker straight back to Open.
//
// Examples:
//
//	b := NewBreaker(2); b.Fail()           => Closed
//	b := NewBreaker(2); b.Fail(); b.Fail() => Open
//	b := NewBreaker(2); b.Fail(); b.Fail(); b.Trips() => 1
func (b *Breaker) Fail() State {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Succeed records a successful call and returns the resulting state. A success
// clears the failure count; a success in HalfOpen closes the breaker again.
//
// Examples:
//
//	b := NewBreaker(2); b.Fail(); b.Succeed(); b.Failures() => 0
func (b *Breaker) Succeed() State {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Probe asks for permission to send one trial call. It reports true only for
// the single goroutine that moves the breaker from Open to HalfOpen; every
// other caller, in any state, gets false.
//
// Examples:
//
//	b := NewBreaker(1); b.Fail(); b.Probe() => true
//	b := NewBreaker(1); b.Fail(); b.Probe(); b.Probe() => false
//	NewBreaker(1).Probe()                   => false
func (b *Breaker) Probe() bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}
