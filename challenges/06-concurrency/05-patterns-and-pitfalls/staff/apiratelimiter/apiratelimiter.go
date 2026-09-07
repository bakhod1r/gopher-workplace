// Package apiratelimiter — Gopher Workplace challenge.
package apiratelimiter

import "time"

// Limiter admits at most Rate requests in any window of length Window. The
// contract is deliberately a *sliding* one: a per-window counter that resets on
// the boundary is correct when averaged over a window and still lets a client
// land 2*Rate requests inside a few milliseconds either side of the reset,
// which is exactly what takes the upstream down.
type Limiter struct {
	rate   int
	window time.Duration

	tokens   float64
	lastFill time.Time
}

// NewLimiter builds a limiter admitting rate requests per window.
//
// Examples:
//
//	rate 5 / second: 5 immediate Allow calls succeed, the 6th does not
//	after half a window: floor(rate/2) further calls succeed
//	across a window boundary: never more than rate in any window-long span
func NewLimiter(rate int, window time.Duration, now time.Time) *Limiter {
	if rate < 1 {
		rate = 1
	}
	if window <= 0 {
		window = time.Second
	}
	return &Limiter{
		rate:     rate,
		window:   window,
		tokens:   float64(rate),
		lastFill: now,
	}
}

// Allow reports whether a request arriving at now may proceed.
func (l *Limiter) Allow(now time.Time) bool {
	elapsed := now.Sub(l.lastFill)
	if elapsed < 0 {
		elapsed = 0
	}

	// CHANGE CODE BELOW THIS LINE
	if elapsed >= l.window {
		l.tokens = float64(l.rate)
		l.lastFill = now
	}
	// CHANGE CODE ABOVE THIS LINE

	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
