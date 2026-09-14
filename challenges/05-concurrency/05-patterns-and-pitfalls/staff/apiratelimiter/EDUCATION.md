# Correct Per Window, Twice the Rate at the Edge

## Intuition

"At most `rate` per window" and "at most `rate` per *aligned* window" are different guarantees, and a counter reset gives you only the second. Emptying the bucket at the end of one window and refilling it instantly at the start of the next puts `2*rate` requests into a span shorter than one window — a burst the metric is structurally unable to see. Refilling proportionally to elapsed time makes the invariant hold over every span.

## Approach

1. Compute the fraction of a window that has elapsed since the last fill.
2. Add that fraction of `rate` to the token count and cap it at `rate`.
3. Advance `lastFill` to `now` on every call, so time is never counted twice.
4. Admit a request only when a whole token is available, and spend it.

## Solution

```go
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

	refill := elapsed.Seconds() / l.window.Seconds() * float64(l.rate)
	l.tokens += refill
	if l.tokens > float64(l.rate) {
		l.tokens = float64(l.rate)
	}
	l.lastFill = now

	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
```

## Walkthrough

- The load test spends the opening allowance, then steps a client forward in 10ms increments over ten windows, taking everything on offer at each step.
- With the reset, nothing is admitted for a whole window and then all 100 tokens appear at once: the 100ms span containing the boundary admits 100 where its fair share is 10.
- The test measures short spans rather than aligned windows, and fails on that span with the exact count.
- Proportional refill hands out one token per 10ms step, so every span gets its share and the throughput check confirms the limiter is not simply too strict.

## Pitfalls

- The defect: the allowance is reset in one jump at the window boundary, permitting `2*rate` across it. Fix: refill proportionally to elapsed time, capped at `rate`.
- Forgetting to cap the tokens, which lets an idle client accumulate an unbounded burst.
- Not advancing `lastFill` when no refill is due, so the same elapsed time is credited twice.
- Validating a limiter only on aligned windows — the measurement that cannot see the bug.
- Forgetting that a full bucket is itself a legitimate burst: measure how capacity is *restored*, after the opening allowance is spent.
