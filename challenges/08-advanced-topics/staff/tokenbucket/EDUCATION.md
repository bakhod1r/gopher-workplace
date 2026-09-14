# Refill By Elapsed Time

## Intuition

The bucket does not tick. It stores when it was last looked at and reconstructs how much accrued in between, so the cost is one subtraction per call regardless of how long the gap was.

## Approach

1. Lock for the whole call.
2. Seed `last` on the first call so no time is credited retroactively.
3. For a positive delta, add `float64(d)/1e9*rate`, clamp to `burst`, and advance `last`.
4. Return false when fewer than one token remains; otherwise decrement and return true.

## Solution

```go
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
// 	b := New(1, 1); b.Allow(0) => true; b.Allow(0) => false
func (b *Bucket) Allow(now int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last == 0 {
		b.last = now
	}
	if d := now - b.last; d > 0 {
		b.tokens += float64(d) / 1e9 * b.rate
		if b.tokens > b.burst {
			b.tokens = b.burst
		}
		b.last = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
```

## Walkthrough

`last` is only advanced inside the positive-delta branch, so a backwards clock leaves the bucket exactly as it was rather than pinning `last` into the past and crediting the gap twice.

## Pitfalls

- Advancing `last` unconditionally, so repeated calls at the same instant discard fractional accrual.
- Clamping before adding, which lets a long idle period overshoot the burst.
- Doing the refill outside the lock, which races two goroutines into crediting the same interval.
