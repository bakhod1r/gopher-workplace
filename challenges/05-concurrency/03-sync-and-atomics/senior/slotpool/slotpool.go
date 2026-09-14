// Package slotpool — Gopher Workplace challenge.
package slotpool

import (
	"sync"
	"sync/atomic"
)

// Pool hands out connection slots to the upstream database. Workers block
// until a slot frees up; the pool never hands out more slots than it has.
type Pool struct {
	mu      sync.Mutex
	cond    *sync.Cond
	free    int
	waiting atomic.Int64
}

// NewPool returns a pool with size free slots.
func NewPool(size int) *Pool {
	p := &Pool{free: size}
	p.cond = sync.NewCond(&p.mu)
	return p
}

// Acquire blocks until a slot is free, takes it, and returns how many slots
// remain. The returned count is never negative: a worker only ever takes a
// slot that exists.
//
// Examples:
//
//	NewPool(2).Acquire()  => 1
//	NewPool(1).Acquire()  => 0
func (p *Pool) Acquire() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.waiting.Add(1)
	// CHANGE CODE BELOW THIS LINE
	if p.free == 0 {
		p.cond.Wait()
	}
	// CHANGE CODE ABOVE THIS LINE
	p.waiting.Add(-1)
	p.free--
	return p.free
}

// Release gives a slot back and wakes the waiting workers.
func (p *Pool) Release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.free++
	p.cond.Broadcast()
}

// Free reports how many slots are available.
func (p *Pool) Free() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.free
}

// Waiting reports how many workers are parked in Acquire.
func (p *Pool) Waiting() int64 { return p.waiting.Load() }
