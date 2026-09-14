// Package poolputnilbug — Gopher Workplace challenge.
package poolputnilbug

import "sync"

// Buffer is the pooled object. Every Buffer remembers which pool built it: a
// pool may only take back what it handed out, or two pools end up sharing
// objects and neither one's accounting means anything.
type Buffer struct {
	Data  []byte
	owner *Pool
}

// Reset clears the buffer for the next borrower, keeping its capacity.
func (b *Buffer) Reset() {
	data := b.Data[:0]
	*b = Buffer{Data: data, owner: b.owner}
}

// Pool hands out Buffers and takes them back.
//
// Put is called from `defer` all over the codebase, which means it is called on
// paths the author never thought about: a nil buffer because an earlier step
// failed, a buffer that came from a different pool, the same buffer twice. None
// of those may corrupt the pool — the next borrower must always get a usable
// object.
type Pool struct {
	mu       sync.Mutex
	free     []*Buffer
	created  int
	rejected int
}

// NewPool returns an empty pool.
func NewPool() *Pool { return &Pool{} }

// Created reports how many Buffers this pool has ever allocated.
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

// Rejected reports how many Put calls this pool refused.
func (p *Pool) Rejected() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rejected
}

// Get returns a Buffer ready for use, reusing a parked one when there is one.
// What it returns is never nil and never dirty.
func (p *Pool) Get() *Buffer {
	p.mu.Lock()
	defer p.mu.Unlock()

	if n := len(p.free); n > 0 {
		b := p.free[n-1]
		p.free[n-1] = nil
		p.free = p.free[:n-1]
		return b
	}
	p.created++
	return &Buffer{owner: p}
}

// Owns reports whether b was handed out by this pool.
func (p *Pool) Owns(b *Buffer) bool {
	return b != nil && b.owner == p
}

// With borrows a buffer, hands it to fn, and always returns it.
func (p *Pool) With(fn func(b *Buffer)) {
	b := p.Get()
	defer p.Put(b)
	fn(b)
}

// CHANGE CODE BELOW THIS LINE

// Put returns b to the pool for reuse.
//
// It accepts only a live buffer this pool built. Anything else — a nil pointer,
// a buffer from another pool, a hand-made &Buffer{} — is refused and counted in
// Rejected, because parking it would hand the next borrower an object that is
// nil, foreign, or shared with somebody who still holds it.
//
// A refused Put is not a panic: it happens on error paths where the caller has
// no idea whether it ever got a buffer, and defensive callers are exactly the
// ones who write `defer p.Put(b)` before checking.
//
// Examples:
//
//	p.Put(nil)              // ignored, Idle() unchanged, Rejected() == 1
//	p.Put(other.Get())      // ignored, Rejected() == 2
//	p.Put(p.Get())          // parked, Idle() == 1
func (p *Pool) Put(b *Buffer) {
	b.Reset()

	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, b)
}

// CHANGE CODE ABOVE THIS LINE
