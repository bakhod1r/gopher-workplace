// Package ringoverwritebug — Gopher Workplace challenge.
package ringoverwritebug

// Ring is a fixed-capacity circular buffer of the most recent samples. It
// never allocates after construction: once full, each push overwrites the
// oldest slot and the window slides forward by one.
type Ring struct {
	buf   []int
	start int
	count int
}

// New builds a ring that holds at most n samples.
//
// Examples:
//
//	New(3) => empty ring with capacity 3
func New(n int) *Ring {
	if n < 1 {
		n = 1
	}
	return &Ring{buf: make([]int, n)}
}

// Push adds a sample, dropping the oldest one when the ring is full.
//
// Examples:
//
//	r := New(2); r.Push(1); r.Push(2); r.Push(3); r.Slice() => []int{2, 3}
func (r *Ring) Push(v int) {
	n := len(r.buf)
	if r.count == n {
		r.buf[r.start] = v
		// CHANGE CODE BELOW THIS LINE
		r.start = 0
		// CHANGE CODE ABOVE THIS LINE
		return
	}
	r.buf[(r.start+r.count)%n] = v
	r.count++
}

// Slice returns the samples in insertion order, oldest first.
//
// Examples:
//
//	New(3).Slice() => []int{}
func (r *Ring) Slice() []int {
	out := make([]int, 0, r.count)
	for i := 0; i < r.count; i++ {
		out = append(out, r.buf[(r.start+i)%len(r.buf)])
	}
	return out
}

// Len reports how many samples the ring currently holds.
func (r *Ring) Len() int { return r.count }

// Sum totals the samples currently in the ring.
//
// Examples:
//
//	New(3).Sum() => 0
func (r *Ring) Sum() int {
	total := 0
	for i := 0; i < r.count; i++ {
		total += r.buf[(r.start+i)%len(r.buf)]
	}
	return total
}
