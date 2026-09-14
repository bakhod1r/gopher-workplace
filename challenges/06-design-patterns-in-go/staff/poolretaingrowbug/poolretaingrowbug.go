// Package poolretaingrowbug — Gopher Workplace challenge.
package poolretaingrowbug

import "sync"

// MaxRetain is the largest buffer the pool is willing to keep between requests.
// Anything that grew past it is a one-off — an unusually large upload, a report
// export — and holding it costs memory for the rest of the process's life to
// save an allocation that happens once an hour.
const MaxRetain = 64 << 10 // 64 KiB

// Buffer is the pooled object.
type Buffer struct {
	Data []byte
}

// Reset clears the buffer for the next borrower, keeping its capacity.
func (b *Buffer) Reset() { b.Data = b.Data[:0] }

// Pool hands out Buffers and takes them back.
//
// A pool is a memory *retention* policy as much as a reuse mechanism: whatever
// it parks is memory that never returns to the heap. Under a workload with a
// long tail of large requests, a pool that keeps everything it is given
// converges on holding one worst-case buffer per concurrent request — the
// classic "the pool is the leak" shape, where RSS climbs to the high-water mark
// and stays.
type Pool struct {
	mu       sync.Mutex
	free     []*Buffer
	created  int
	discards int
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

// Discards reports how many returned Buffers the pool refused to keep.
func (p *Pool) Discards() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.discards
}

// RetainedBytes reports the total capacity the pool is holding — the memory that
// will not be released while the pool lives.
func (p *Pool) RetainedBytes() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	total := 0
	for _, b := range p.free {
		total += cap(b.Data)
	}
	return total
}

// Get returns a Buffer ready for use, reusing a parked one when there is one.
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
	return &Buffer{}
}

// With borrows a buffer, hands it to fn, and always returns it.
func (p *Pool) With(fn func(b *Buffer)) {
	b := p.Get()
	defer p.Put(b)
	fn(b)
}

// CHANGE CODE BELOW THIS LINE

// Put returns b to the pool.
//
// The pool keeps buffers that are worth keeping. A buffer that grew beyond
// MaxRetain is **not** parked: it is dropped so the garbage collector can
// reclaim the oversized array, and the drop is counted in Discards. Retaining it
// would trade a rare allocation for permanent memory, and a handful of large
// requests would leave the process holding their peak forever.
//
// A nil buffer is ignored. Everything at or under MaxRetain is reset and parked
// as usual.
//
// Examples:
//
//	small := p.Get(); small.Data = append(small.Data, make([]byte, 1024)...)
//	p.Put(small)               // parked; Idle() == 1
//	huge := p.Get(); huge.Data = append(huge.Data, make([]byte, 8<<20)...)
//	p.Put(huge)                // dropped; Discards() == 1
//	p.RetainedBytes()          => at most MaxRetain per parked buffer
func (p *Pool) Put(b *Buffer) {
	if b == nil {
		return
	}
	b.Reset()

	p.mu.Lock()
	defer p.mu.Unlock()
	p.free = append(p.free, b)
}

// CHANGE CODE ABOVE THIS LINE
