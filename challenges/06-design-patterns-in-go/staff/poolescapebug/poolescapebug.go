// Package poolescapebug — Gopher Workplace challenge.
package poolescapebug

import "sync"

// Buffer is the pooled object. The whole point of pooling it is that the array
// behind Data survives from one borrower to the next.
type Buffer struct {
	Data []byte
	// Uses counts how many times this buffer has been borrowed. It is here to
	// make reuse observable: a pool that really reuses one buffer hands back a
	// rising count, one that quietly allocates always reports 1.
	Uses int
}

// Reset clears the buffer for the next borrower, keeping capacity.
func (b *Buffer) Reset() {
	b.Data = b.Data[:0]
}

// Pool hands out Buffers and takes them back.
//
// It exists for one reason: to keep the allocated arrays alive between requests
// so the request path does not allocate. Any implementation that hands the
// caller something freshly allocated is a pool in name only — it still returns
// correct buffers, still passes every functional test, and still allocates once
// per request, which is precisely the cost it was added to remove.
type Pool struct {
	mu      sync.Mutex
	free    []*Buffer
	created int
}

// NewPool returns an empty pool.
func NewPool() *Pool { return &Pool{} }

// Created reports how many Buffers the pool has ever built.
func (p *Pool) Created() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.created
}

// Idle reports how many Buffers are parked right now.
func (p *Pool) Idle() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.free)
}

// Put returns b to the pool, reset and ready for the next borrower. A nil
// buffer is ignored.
func (p *Pool) Put(b *Buffer) {
	if b == nil {
		return
	}
	b.Reset()

	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, b)
}

// With borrows a buffer, hands it to fn, and always returns it.
func (p *Pool) With(fn func(b *Buffer)) {
	b := p.Get()
	defer p.Put(b)
	fn(b)
}

// CHANGE CODE BELOW THIS LINE

// Get returns a Buffer ready for use, reusing a parked one when there is one.
//
// What it returns must **be** the pooled object, not a copy of it: the caller's
// appends have to grow the array the pool is holding, or the capacity is thrown
// away at the end of every request and the pool recycles nothing. A borrow from
// a non-empty pool must not allocate at all.
//
// Examples:
//
//	b := p.Get(); p.Put(b); again := p.Get()
//	again == b        => true   // the same object, not an equal one
//	again.Uses        => 2
//	// and across a thousand borrow/return cycles:
//	p.Created()       => 1
func (p *Pool) Get() *Buffer {
	p.mu.Lock()
	defer p.mu.Unlock()

	if n := len(p.free); n > 0 {
		parked := p.free[n-1]
		p.free[n-1] = nil
		p.free = p.free[:n-1]

		handed := *parked
		handed.Uses++
		return &handed
	}

	p.created++
	return &Buffer{Uses: 1}
}

// CHANGE CODE ABOVE THIS LINE
