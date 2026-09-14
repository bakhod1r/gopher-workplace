// Package poolgrowbug — Gopher Workplace challenge.
package poolgrowbug

import "sync"

// MaxKeep is the largest buffer capacity worth recycling. Anything bigger came
// from an outlier payload and would pin that memory for the life of the
// process.
const MaxKeep = 1 << 12 // 4 KiB

// BufPool recycles byte buffers.
type BufPool struct {
	pool sync.Pool
	kept int // buffers accepted back, for the tests
	mu   sync.Mutex
}

// NewBufPool returns a pool whose fresh buffers start at 256 bytes.
func NewBufPool() *BufPool {
	p := &BufPool{}
	p.pool.New = func() any { b := make([]byte, 0, 256); return &b }
	return p
}

// Get returns a zero-length buffer to write into.
func (p *BufPool) Get() *[]byte {
	b := p.pool.Get().(*[]byte)
	*b = (*b)[:0]
	return b
}

// Put offers a buffer back. Buffers grown beyond MaxKeep are dropped rather
// than recycled, so one outlier payload does not leave a permanently oversized
// buffer in the pool.
//
// Examples:
//
//	Put(a 1 MiB buffer) => dropped, Kept() unchanged
func (p *BufPool) Put(b *[]byte) {
	// CHANGE CODE BELOW THIS LINE
	p.record()
	p.pool.Put(b)
	// CHANGE CODE ABOVE THIS LINE
}

func (p *BufPool) record() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.kept++
}

// Kept reports how many buffers the pool has accepted back.
func (p *BufPool) Kept() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.kept
}
