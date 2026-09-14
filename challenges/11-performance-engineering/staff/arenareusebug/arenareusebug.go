// Package arenareusebug — Gopher Workplace challenge.
package arenareusebug

// Arena is a bump allocator over one preallocated block. The sample collector
// carves per-stack scratch regions out of it so that a capture performs no heap
// allocation of its own.
type Arena struct {
	buf []byte
	off int
}

// NewArena returns an arena backed by a block of size bytes.
func NewArena(size int) *Arena { return &Arena{buf: make([]byte, size)} }

// Used reports how many bytes of the block have been handed out.
func (a *Arena) Used() int { return a.off }

// Alloc hands out the next n bytes of the block. The returned region belongs to
// the caller until the next Reset: growing it must never reach into a region
// that was handed to somebody else. Alloc must not allocate on the heap.
//
// Alloc returns nil when the block has no room left.
//
// Examples:
//
//	NewArena(8).Alloc(4) => a 4-byte region
func (a *Arena) Alloc(n int) []byte {
	if n < 0 || a.off+n > len(a.buf) {
		return nil
	}
	off := a.off
	a.off += n
	// CHANGE CODE BELOW THIS LINE
	return a.buf[off : off+n]
	// CHANGE CODE ABOVE THIS LINE
}

// Reset returns the whole block to the arena. Regions handed out before a Reset
// must not be used after it.
func (a *Arena) Reset() {
	clear(a.buf[:a.off])
	a.off = 0
}
