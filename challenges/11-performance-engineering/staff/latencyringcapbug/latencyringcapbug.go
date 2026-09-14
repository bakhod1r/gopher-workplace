// Package latencyringcapbug — Gopher Workplace challenge.
package latencyringcapbug

// Ring holds the most recent latency samples, in nanoseconds, in arrival
// order. It is deliberately bounded: the exporter reads the window every few
// seconds, and the process must not carry more samples than the window holds
// however fast the samples arrive.
type Ring struct {
	capacity int
	buf      []int64
}

// New returns a ring that holds at most capacity samples. capacity must be
// positive.
func New(capacity int) *Ring {
	return &Ring{capacity: capacity, buf: make([]int64, 0, capacity)}
}

// Add records one sample. Once the ring is full, the oldest sample is dropped
// to make room, so Len never exceeds the capacity and the backing array stops
// growing within a small constant factor of it.
//
// Examples:
//
//	r := New(2); Add(1); Add(2); Add(3) => Samples() == [2 3]
func (r *Ring) Add(v int64) {
	r.buf = append(r.buf, v)
	// CHANGE CODE BELOW THIS LINE
	if len(r.buf) > cap(r.buf) {
		copy(r.buf, r.buf[1:])
		r.buf = r.buf[:r.capacity]
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Len reports how many samples the ring currently holds.
func (r *Ring) Len() int { return len(r.buf) }

// Cap reports the configured bound.
func (r *Ring) Cap() int { return r.capacity }

// Storage reports how many samples the backing array can hold. It is what the
// process actually pays for, and it must stay proportional to the configured
// bound rather than to the number of samples that have arrived.
func (r *Ring) Storage() int { return cap(r.buf) }

// Samples returns the retained samples, oldest first.
func (r *Ring) Samples() []int64 { return r.buf }

// Max reports the largest retained sample, or 0 when the ring is empty.
func (r *Ring) Max() int64 {
	var m int64
	for _, v := range r.buf {
		if v > m {
			m = v
		}
	}
	return m
}
