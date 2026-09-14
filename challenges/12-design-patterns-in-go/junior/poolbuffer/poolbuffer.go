// Package poolbuffer — Gopher Workplace challenge.
package poolbuffer

import "sync"

// BufferPool hands out reusable byte buffers of at least Size bytes of
// capacity. The zero BufferPool is not usable — build one with NewBufferPool.
type BufferPool struct {
	size int
	pool sync.Pool
}

// NewBufferPool returns a pool whose buffers have at least size bytes of
// capacity. A size below 1 is treated as 1.
func NewBufferPool(size int) *BufferPool {
	// TODO(candidate): store the size and install a New function on the pool
	// that makes a fresh empty buffer with that capacity.
	panic("not implemented")
}

// Get returns a buffer ready to be appended to: length 0, capacity at least the
// pool's size. It either reuses a buffer handed back by Put or makes a new one.
//
// Examples:
//
//	p := NewBufferPool(64)
//	b := p.Get()   // len(b) == 0, cap(b) >= 64
func (p *BufferPool) Get() []byte {
	// TODO(candidate): take a buffer from the pool and return it empty.
	panic("not implemented")
}

// Put returns b to the pool for reuse. A buffer whose capacity is below the
// pool's size is dropped rather than pooled, so Get never hands out a buffer
// that is too small.
//
// Examples:
//
//	p := NewBufferPool(64)
//	p.Put(make([]byte, 0, 64))  // pooled
//	p.Put(make([]byte, 0, 8))   // dropped, too small
func (p *BufferPool) Put(b []byte) {
	// TODO(candidate): ignore buffers that are too small, pool the rest.
	panic("not implemented")
}

// Join concatenates parts with sep between them, building the result in a
// pooled buffer and returning that buffer to the pool before it returns.
//
// Examples:
//
//	Join(nil, ",")                     => ""
//	Join([]string{"a"}, ",")           => "a"
//	Join([]string{"a", "b", "c"}, "-") => "a-b-c"
func (p *BufferPool) Join(parts []string, sep string) string {
	// TODO(candidate): Get a buffer, append into it, Put it back, return the
	// finished string.
	panic("not implemented")
}
