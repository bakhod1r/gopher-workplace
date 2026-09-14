// Package idallocator — Gopher Workplace challenge.
package idallocator

import "sync/atomic"

// Allocator hands out unique order IDs from a pre-allocated block. Every API
// worker draws from it concurrently, and a duplicate ID means two customers
// share an order — so the draw is a single atomic word rather than a lock.
type Allocator struct {
	next  atomic.Int64
	limit int64
}

// NewAllocator returns an allocator over the block [0, limit).
func NewAllocator(limit int64) *Allocator {
	return &Allocator{limit: limit}
}

// Next draws the next ID. It reports false once the block is exhausted.
//
// Examples:
//
//	a := NewAllocator(2); a.Next()  => 0, true
//	a := NewAllocator(0); a.Next()  => 0, false
func (a *Allocator) Next() (int64, bool) {
	// CHANGE CODE BELOW THIS LINE
	n := a.next.Load()
	if n >= a.limit {
		return 0, false
	}
	a.next.Store(n + 1)
	return n, true
	// CHANGE CODE ABOVE THIS LINE
}

// Issued reports how many IDs have been drawn.
func (a *Allocator) Issued() int64 {
	n := a.next.Load()
	if n > a.limit {
		return a.limit
	}
	return n
}

// Remaining reports how many IDs are left in the block.
func (a *Allocator) Remaining() int64 {
	return a.limit - a.Issued()
}
