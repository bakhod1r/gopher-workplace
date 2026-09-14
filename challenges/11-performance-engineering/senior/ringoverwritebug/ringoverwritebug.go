// Package ringoverwritebug — Gopher Workplace challenge.
package ringoverwritebug

// Ring keeps the most recent n latency samples in a fixed-size buffer, so a
// long-running process holds a bounded amount of memory.
type Ring struct {
	buf   []int64
	pos   int
	count int
}

// NewRing returns a Ring holding at most n samples. n <= 0 keeps nothing.
func NewRing(n int) *Ring {
	if n < 0 {
		n = 0
	}
	return &Ring{buf: make([]int64, n)}
}

// Add records one sample, overwriting the oldest once the buffer is full.
func (r *Ring) Add(v int64) {
	if len(r.buf) == 0 {
		return
	}
	r.buf[r.pos] = v
	r.pos = (r.pos + 1) % len(r.buf)
	if r.count < len(r.buf) {
		r.count++
	}
}

// Snapshot returns the retained samples in the order they were added, oldest
// first. The result is a copy: later Adds do not change it.
//
// Examples:
//
//	NewRing(3), Add 1,2,3,4 => Snapshot [2 3 4]
func (r *Ring) Snapshot() []int64 {
	out := make([]int64, 0, r.count)
	if len(r.buf) == 0 {
		return out
	}
	// CHANGE CODE BELOW THIS LINE
	start := 0
	// CHANGE CODE ABOVE THIS LINE
	for i := 0; i < r.count; i++ {
		out = append(out, r.buf[(start+i)%len(r.buf)])
	}
	return out
}
