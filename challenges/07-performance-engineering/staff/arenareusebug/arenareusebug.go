// Package arenareusebug — Gopher Workplace challenge.
package arenareusebug

// Arena is a bump allocator. It hands out byte slices carved from large
// chunks and, once a round of work is finished, Reset makes every byte
// available again without returning the chunks to the garbage collector.
type Arena struct {
	chunks    [][]byte
	chunkSize int
	cur       int
	off       int
	made      int
}

// NewArena builds an arena whose chunks are chunkSize bytes each.
//
// Examples:
//
//	NewArena(1024).Chunks() => 0
func NewArena(chunkSize int) *Arena {
	if chunkSize < 1 {
		chunkSize = 1
	}
	return &Arena{chunkSize: chunkSize}
}

// Chunks reports how many chunks the arena is holding.
func (a *Arena) Chunks() int { return len(a.chunks) }

// ChunksAllocated reports how many chunks the arena has ever asked the
// runtime for. Reuse means this number stops growing once the workload
// reaches its steady state.
func (a *Arena) ChunksAllocated() int { return a.made }

// Bytes reports the total memory the arena is holding across all chunks.
func (a *Arena) Bytes() int {
	total := 0
	for _, c := range a.chunks {
		total += len(c)
	}
	return total
}

// Alloc carves n bytes out of the arena. The contents are undefined: a bump
// allocator hands back whatever the previous round left there.
//
// Examples:
//
//	a := NewArena(64); len(a.Alloc(10))     => 10
//	a := NewArena(64); a.Alloc(10); a.Chunks() => 1
//	a := NewArena(64); a.Alloc(64); a.Alloc(1); a.Chunks() => 2
func (a *Arena) Alloc(n int) []byte {
	if n < 0 {
		n = 0
	}
	for a.cur < len(a.chunks) {
		if a.off+n <= len(a.chunks[a.cur]) {
			b := a.chunks[a.cur][a.off : a.off+n : a.off+n]
			a.off += n
			return b
		}
		a.cur++
		a.off = 0
	}
	size := max(a.chunkSize, n)
	c := make([]byte, size)
	a.made++
	a.chunks = append(a.chunks, c)
	a.cur = len(a.chunks) - 1
	a.off = n
	return c[0:n:n]
}

// Reset rewinds the arena to empty so the next round of work reuses the
// chunks already allocated.
//
// Examples:
//
//	a := NewArena(64); a.Alloc(10); a.Reset(); a.Chunks() => 1
func (a *Arena) Reset() {
	// CHANGE CODE BELOW THIS LINE
	a.chunks = a.chunks[:0]
	a.cur = 0
	a.off = 0
	// CHANGE CODE ABOVE THIS LINE
}

// Round runs one round of work: it resets the arena and then makes count
// allocations of size bytes each, returning the last slice handed out.
//
// Examples:
//
//	a := NewArena(1024); len(a.Round(4, 16)) => 16
func (a *Arena) Round(count, size int) []byte {
	a.Reset()
	var last []byte
	for i := 0; i < count; i++ {
		last = a.Alloc(size)
	}
	return last
}
