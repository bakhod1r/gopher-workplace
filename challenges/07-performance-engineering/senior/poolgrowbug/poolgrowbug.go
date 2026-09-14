// Package poolgrowbug — Gopher Workplace challenge.
package poolgrowbug

// MaxRetainedCap is the largest buffer the pool is allowed to hold on to.
// Anything bigger is a one-off spike: reusing it would pin megabytes for the
// lifetime of the process to save one allocation.
const MaxRetainedCap = 4096

// BufferPool is a deterministic free list of byte buffers.
type BufferPool struct {
	free [][]byte
}

// Get returns an empty buffer, recycled when one is available.
//
// Examples:
//
//	(&BufferPool{}).Get() => []byte{} with cap 64
func (p *BufferPool) Get() []byte {
	if n := len(p.free); n > 0 {
		b := p.free[n-1]
		p.free = p.free[:n-1]
		return b[:0]
	}
	return make([]byte, 0, 64)
}

// Put offers a buffer back to the pool. Buffers larger than MaxRetainedCap are
// dropped so a single oversized request cannot inflate the pool permanently.
//
// Examples:
//
//	Put(make([]byte, 0, 64))      => retained
//	Put(make([]byte, 0, 1<<20))   => dropped
func (p *BufferPool) Put(b []byte) {
	// CHANGE CODE BELOW THIS LINE
	p.free = append(p.free, b[:0])
	// CHANGE CODE ABOVE THIS LINE
}

// RetainedBytes reports the total capacity the pool is currently pinning.
//
// Examples:
//
//	(&BufferPool{}).RetainedBytes() => 0
func (p *BufferPool) RetainedBytes() int {
	total := 0
	for _, b := range p.free {
		total += cap(b)
	}
	return total
}

// Len reports how many buffers the pool holds.
func (p *BufferPool) Len() int { return len(p.free) }

// Handle grows a pooled buffer to hold n bytes and returns it to the pool.
//
// Examples:
//
//	Handle(p, 10) => 10
func Handle(p *BufferPool, n int) int {
	b := p.Get()
	b = append(b, make([]byte, n)...)
	got := len(b)
	p.Put(b)
	return got
}
