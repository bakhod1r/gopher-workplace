// Package admissionlimit — Gopher Workplace challenge.
package admissionlimit

import "sync/atomic"

// Limiter caps how many requests may be in flight against a downstream service
// at once. It is on the request path, so it must be lock-free and allocation
// free — but the cap is a hard contract with the downstream team.
type Limiter struct {
	limit    int64
	inFlight atomic.Int64

	// afterLoad, when set, runs between reading the in-flight count and
	// acting on it. Tests use it to pin the interleaving; production leaves
	// it nil.
	afterLoad func()
}

// NewLimiter returns a limiter admitting at most limit concurrent requests.
// A limit of zero or less admits one.
func NewLimiter(limit int64) *Limiter {
	if limit < 1 {
		limit = 1
	}
	return &Limiter{limit: limit}
}

func (l *Limiter) hook() {
	if l.afterLoad != nil {
		l.afterLoad()
	}
}

// InFlight returns the number of admitted requests that have not been released.
func (l *Limiter) InFlight() int64 {
	return l.inFlight.Load()
}

// Release returns a slot taken by a successful Acquire.
func (l *Limiter) Release() {
	l.inFlight.Add(-1)
}

// Acquire takes a slot, or reports false when the limiter is at its cap.
//
// Examples:
//
//	NewLimiter(2): Acquire, Acquire   => true, true
//	then Acquire                      => false
//	then Release, Acquire             => true
func (l *Limiter) Acquire() bool {
	// CHANGE CODE BELOW THIS LINE
	current := l.inFlight.Load()
	l.hook()

	if current >= l.limit {
		return false
	}
	l.inFlight.Add(1)

	return true
	// CHANGE CODE ABOVE THIS LINE
}
