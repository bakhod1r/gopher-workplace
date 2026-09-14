// Package arenaalign — Gopher Workplace challenge.
package arenaalign

// Bump carves regions out of one fixed backing allocation.
type Bump struct {
	buf []byte
	off uintptr
}

// NewBump returns a bump allocator of size bytes.
func NewBump(size int) *Bump {
	if size < 0 {
		size = 0
	}
	return &Bump{buf: make([]byte, size)}
}

// Offset reports how many bytes of the backing array have been consumed,
// padding included.
func (b *Bump) Offset() int { return int(b.off) }

// Cap reports the total size of the backing array.
func (b *Bump) Cap() int { return len(b.buf) }

// Reset rewinds the cursor. Every region handed out before the reset is
// invalidated.
func (b *Bump) Reset() { b.off = 0 }

// Base returns the whole backing array, so a caller can compute the offset
// of a region it was handed.
func (b *Bump) Base() []byte { return b.buf }

// Carve returns the next n bytes of the backing array. The region starts at
// an offset that is a multiple of align, so a value of that width may be
// stored in it. align must be a power of two.
//
// Carve never grows the backing array: when the remaining space cannot hold
// the region, it reports false and consumes nothing.
//
// Examples:
//
//	b := NewBump(64); b.Carve(1, 1); b.Carve(8, 8) => a region at offset 8, true
func (b *Bump) Carve(n int, align uintptr) ([]byte, bool) {
	if n < 0 || align == 0 || align&(align-1) != 0 {
		return nil, false
	}
	// CHANGE CODE BELOW THIS LINE
	start := b.off
	// CHANGE CODE ABOVE THIS LINE
	if start > uintptr(len(b.buf)) || uintptr(n) > uintptr(len(b.buf))-start {
		return nil, false
	}
	end := start + uintptr(n)
	b.off = end
	return b.buf[start:end:end], true
}
