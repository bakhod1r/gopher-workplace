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
		// CHANGE CODE BELOW THIS LINE
		return err
		// CHANGE CODE ABOVE THIS LINE
	}

	<-l.permits
	return nil
}
