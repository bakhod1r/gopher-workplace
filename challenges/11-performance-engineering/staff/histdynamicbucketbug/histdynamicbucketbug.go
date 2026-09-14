// Package histdynamicbucketbug — Gopher Workplace challenge.
package histdynamicbucketbug

// Hist is a latency histogram whose upper bounds are widened on demand.
// bounds holds the ascending upper bounds; counts holds one counter per bound
// plus a final overflow counter for values above the top bound, so
// len(counts) == len(bounds)+1 always holds.
type Hist struct {
	bounds []float64
	counts []uint64
}

// New returns a histogram with one bucket bounded at first, plus the overflow
// counter above it.
func New(first float64) *Hist {
	return &Hist{bounds: []float64{first}, counts: make([]uint64, 2)}
}

// Observe records one value. Values above the top bound land in the overflow
// counter; the histogram is never widened by an observation.
//
// Examples:
//
//	h := New(4); h.Observe(1) => Count(0) == 1
func (h *Hist) Observe(v float64) {
	for i, b := range h.bounds {
		if v <= b {
			h.counts[i]++
			return
		}
	}
	h.counts[len(h.counts)-1]++
}

// Widen doubles the top bound until v is covered, so later observations of
// that size get their own bucket. The counters already recorded keep their
// buckets: the new bounds start empty, and whatever was already in overflow
// stays in overflow — those values were never attributed to a range, so they
// cannot be placed in one now. The overflow counter is the last element of
// counts both before and after widening.
func (h *Hist) Widen(v float64) {
	for h.bounds[len(h.bounds)-1] < v {
		h.bounds = append(h.bounds, h.bounds[len(h.bounds)-1]*2)
		// CHANGE CODE BELOW THIS LINE
		h.counts = append(h.counts, 0)
		// CHANGE CODE ABOVE THIS LINE
	}
}

// Count reports the counter at index i. Index len(Bounds()) is the overflow
// counter.
func (h *Hist) Count(i int) uint64 { return h.counts[i] }

// Bounds returns the current upper bounds.
func (h *Hist) Bounds() []float64 { return h.bounds }

// Overflow reports the counter above the top bound.
func (h *Hist) Overflow() uint64 { return h.counts[len(h.counts)-1] }

// Total reports every value observed, across all buckets.
func (h *Hist) Total() uint64 {
	var n uint64
	for _, c := range h.counts {
		n += c
	}
	return n
}
