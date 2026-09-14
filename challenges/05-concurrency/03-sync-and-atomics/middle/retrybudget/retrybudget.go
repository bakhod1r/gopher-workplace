// Package retrybudget — Gopher Workplace challenge.
package retrybudget

import (
	"sync"
	"sync/atomic"
)

// Budget caps retries as a proportion of real traffic. Retrying every failed
// call is how a struggling dependency gets finished off: the callers double
// their load precisely when the callee is least able to take it. A retry
// budget bounds the damage — retries may not exceed a percentage of the
// requests actually sent, plus a small floor so that low-traffic clients can
// still retry at all. The decision reads three fields and writes one, so it
// lives inside a single critical section.
type Budget struct {
	mu         sync.Mutex
	requests   int64
	retries    int64
	ratio      int64 // permitted retries as a percentage of requests
	minRetries int64 // floor, so a quiet client can still retry
	epoch      int64
	allowed    atomic.Int64
	denied     atomic.Int64
}

// NewBudget returns a Budget permitting minRetries retries plus ratio percent
// of the requests seen. A negative ratio or floor is clamped to zero.
//
// Examples:
//
//	NewBudget(10, 3).Retries()  => 0
//	NewBudget(-5, -2).Ratio()   => 0
func NewBudget(ratio, minRetries int64) *Budget {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Request records that a real (non-retry) call was sent, which is what earns
// retry allowance.
//
// Examples:
//
//	b := NewBudget(10, 0); b.Request(); b.Requests() => 1
func (b *Budget) Request() {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// AllowRetry reports whether one more retry fits in the budget, and consumes
// the allowance when it does.
//
// Examples:
//
//	b := NewBudget(10, 0); b.Request(); b.AllowRetry() => false (0.1 rounds to 0)
//	b := NewBudget(10, 1); b.AllowRetry()              => true  (the floor)
//	b := NewBudget(10, 0); 100 requests; b.AllowRetry() => true  (10 permitted)
func (b *Budget) AllowRetry() bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Roll starts a new accounting window, forgetting the requests and retries of
// the previous one, and returns the new epoch number.
//
// Examples:
//
//	b := NewBudget(10, 1); b.AllowRetry(); b.Roll(); b.Retries() => 0
func (b *Budget) Roll() int64 {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Requests returns the requests recorded in the current window.
func (b *Budget) Requests() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.requests
}

// Retries returns the retries granted in the current window.
func (b *Budget) Retries() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.retries
}

// Epoch returns the current window number.
func (b *Budget) Epoch() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.epoch
}

// Ratio returns the configured percentage.
func (b *Budget) Ratio() int64 { return b.ratio }

// Allowed returns how many retries were ever granted.
func (b *Budget) Allowed() int64 { return b.allowed.Load() }

// Denied returns how many retries were ever refused.
func (b *Budget) Denied() int64 { return b.denied.Load() }
