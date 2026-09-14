// Package poolcapleakbug — Gopher Workplace challenge.
package poolcapleakbug

// Pool hands out reusable byte buffers. It is deliberately conservative: it
// keeps at most MaxItems buffers, and it only keeps buffers up to MaxCap
// bytes, so an occasional oversized request cannot pin a large allocation in
// the pool forever.
type Pool struct {
	free     [][]byte
	maxCap   int
	maxItems int
	kept     int
	dropped  int
}

// NewPool builds a pool that retains at most maxItems buffers, none larger
// than maxCap bytes.
//
// Examples:
//
//	NewPool(1024, 4).Retained() => 0
func NewPool(maxCap, maxItems int) *Pool {
	return &Pool{maxCap: max(maxCap, 1), maxItems: max(maxItems, 1)}
}

// Get returns a buffer with length 0 and room for at least n bytes, reusing a
// pooled buffer when one is big enough.
//
// Examples:
//
//	p := NewPool(1024, 4); len(p.Get(10))     => 0
//	p := NewPool(1024, 4); cap(p.Get(10)) >= 10 => true
func (p *Pool) Get(n int) []byte {
	for i := len(p.free) - 1; i >= 0; i-- {
		b := p.free[i]
		if cap(b) >= n {
			p.free = append(p.free[:i], p.free[i+1:]...)
			return b[:0]
		}
	}
	return make([]byte, 0, n)
}

// Put returns a buffer to the pool.
//
// A buffer larger than the pool's MaxCap is not retained, and neither is one
// that would push the pool past MaxItems: both are simply dropped for the GC.
//
// Examples:
//
//	p := NewPool(1024, 4); p.Put(make([]byte, 0, 64)); p.Retained()      => 64
//	p := NewPool(1024, 4); p.Put(make([]byte, 0, 1<<20)); p.Retained()   => 0
//	p := NewPool(1024, 1); p.Put(make([]byte, 0, 8)); p.Put(make([]byte, 0, 8)); p.Len() => 1
func (p *Pool) Put(b []byte) {
	// CHANGE CODE BELOW THIS LINE
	p.free = append(p.free, b[:0])
	p.kept++
	// CHANGE CODE ABOVE THIS LINE
}

// Retained reports the total capacity the pool is holding on to.
func (p *Pool) Retained() int {
	total := 0
	for _, b := range p.free {
		total += cap(b)
	}
	return total
}

// Len reports how many buffers the pool is holding.
func (p *Pool) Len() int { return len(p.free) }

// Kept reports how many buffers the pool has accepted.
func (p *Pool) Kept() int { return p.kept }

// Dropped reports how many buffers the pool has refused to retain.
func (p *Pool) Dropped() int { return p.dropped }

// MaxCap reports the largest buffer capacity the pool will retain.
func (p *Pool) MaxCap() int { return p.maxCap }

// MaxItems reports how many buffers the pool will retain.
func (p *Pool) MaxItems() int { return p.maxItems }
