// Package latencyringcapbug — Gopher Workplace challenge.
package latencyringcapbug

// Ring is a fixed-size window over the most recent latency samples, in
// microseconds. It allocates its storage once and never grows: the oldest
// sample is overwritten by the newest.
type Ring struct {
	buf   []int64
	size  int
	count int64
}

// NewRing builds a ring that retains the newest size samples. A size of zero
// or less is treated as one.
//
// Examples:
//
//	NewRing(4).Len() => 0
//	NewRing(4).Cap() => 4
func NewRing(size int) *Ring {
	n := max(size, 1)
	return &Ring{buf: make([]int64, n), size: n}
}

// Push records one sample, evicting the oldest when the window is full.
//
// Examples:
//
//	r := NewRing(2); r.Push(1); r.Push(2); r.Snapshot()          => [1 2]
//	r := NewRing(2); r.Push(1); r.Push(2); r.Push(3); r.Snapshot() => [2 3]
//	r := NewRing(2); r.Push(1); r.Push(2); r.Push(3); r.Cap()      => 2
func (r *Ring) Push(v int64) {
	// CHANGE CODE BELOW THIS LINE
	r.buf = append(r.buf, v)
	// CHANGE CODE ABOVE THIS LINE
	r.count++
}

// PushAll records every sample in vs, in order.
//
// Examples:
//
//	r := NewRing(3); r.PushAll([]int64{1, 2, 3, 4}); r.Snapshot() => [2 3 4]
func (r *Ring) PushAll(vs []int64) {
	for _, v := range vs {
		r.Push(v)
	}
}

// Snapshot returns the retained window, oldest sample first.
func (r *Ring) Snapshot() []int64 {
	n := r.Len()
	out := make([]int64, 0, n)
	start := r.count - int64(n)
	for i := int64(0); i < int64(n); i++ {
		out = append(out, r.buf[(start+i)%int64(r.size)])
	}
	return out
}

// Len reports how many samples the window currently holds.
func (r *Ring) Len() int { return min(int(r.count), r.size) }

// Cap reports the storage the ring is holding. It must never exceed the size
// the ring was built with.
func (r *Ring) Cap() int { return cap(r.buf) }

// Newest reports the most recent sample, or 0 when there is none.
func (r *Ring) Newest() int64 {
	if r.count == 0 {
		return 0
	}
	return r.buf[(r.count-1)%int64(r.size)]
}
