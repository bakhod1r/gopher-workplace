# A Permit Lost on the Error Path

## Intuition

A buffered channel used as a semaphore has no owner and no bookkeeping: the count *is* the buffer. A path that returns without receiving does not fail loudly, it simply removes one permit from the system forever. With a limit of four, four failed jobs are enough to reduce a tenant's quota to nothing, and the symptom — throughput decaying over hours — looks nothing like the cause.

## Approach

1. Return the permit on the error path before returning the error.
2. Better still, take the permit and immediately `defer func() { <-l.permits }()` so every path is covered.
3. Keep the live/peak accounting symmetric with it.
4. The success path is unchanged.

## Solution

```go
// Package quotasemaphore — Gopher Workplace challenge.
package quotasemaphore

import "sync/atomic"

// Job is one unit of work run under the tenant's concurrency quota.
type Job func() error

// Limiter admits at most a fixed number of jobs at once — the tenant's paid
// concurrency quota. Every admitted job holds a permit, and every permit must
// come back, on the failure path exactly as much as on the success path: a
// permit lost to an error is gone for the process lifetime.
type Limiter struct {
	permits chan struct{}
	live    atomic.Int64
	peak    atomic.Int64
}

// NewLimiter builds a limiter admitting at most limit jobs at a time.
//
// Examples:
//
//	Do(job that succeeds) => nil, permit returned
//	Do(job that fails)    => the job's error, permit returned
//	limit=4, 100_000 jobs => peak concurrency of exactly 4, all jobs run
func NewLimiter(limit int) *Limiter {
	if limit < 1 {
		limit = 1
	}
	return &Limiter{permits: make(chan struct{}, limit)}
}

// Peak reports the highest number of jobs that ran at the same time.
func (l *Limiter) Peak() int64 { return l.peak.Load() }

// Do runs job under the quota, blocking until a permit is free.
func (l *Limiter) Do(job Job) error {
	l.permits <- struct{}{}

	cur := l.live.Add(1)
	for {
		old := l.peak.Load()
		if cur <= old || l.peak.CompareAndSwap(old, cur) {
			break
		}
	}

	err := job()
	l.live.Add(-1)

	if err != nil {
		<-l.permits
		return err
	}

	<-l.permits
	return nil
}
```

## Walkthrough

- `all_fail` runs a thousand failing jobs through a limiter of four.
- The first four failures consume the four permits and never return them; the fifth `Do` blocks forever on the send.
- The test's bounded wait reports the stall — with the count of jobs that did run — instead of hanging.
- Returning the permit on the error path lets all 100,000 jobs finish while the peak-concurrency probe confirms the quota was still enforced.

## Pitfalls

- The defect: the error path returns without receiving from `permits`, leaking one permit per failure. Fix: release before returning, ideally with `defer`.
- Releasing before the job runs, which makes the quota meaningless.
- A panic inside the job, which leaks a permit for the same reason unless `defer` is used.
- Reading `len(permits)` to decide whether to admit — a check-then-act that admits over the limit under contention.
