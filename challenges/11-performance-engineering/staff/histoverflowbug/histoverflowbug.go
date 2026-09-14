// Package histoverflowbug — Gopher Workplace challenge.
package histoverflowbug

// count is the integer type one histogram bucket's tally is kept in. The
// histogram is replicated per route and per pod, so the team picked the
// narrowest type they thought would do — and a bucket has to hold every
// request that lands in it for a whole scrape interval.
//
// CHANGE CODE BELOW THIS LINE
type count = uint16

// CHANGE CODE ABOVE THIS LINE

// Histogram counts samples into fixed buckets defined by ascending inclusive
// upper bounds, plus one overflow bucket.
type Histogram struct {
	bounds []int64
	counts []count
}

// New builds a histogram over the given ascending upper bounds.
//
// Examples:
//
//	New([]int64{10, 20}).Buckets() => 3
func New(bounds []int64) *Histogram {
	return &Histogram{
		bounds: append([]int64(nil), bounds...),
		counts: make([]count, len(bounds)+1),
	}
}

// Observe records one sample.
//
// Examples:
//
//	h := New([]int64{10}); h.Observe(5); h.Count(0) => 1
//	h := New([]int64{10}); h.Observe(50); h.Count(1) => 1
//	h := New([]int64{10}); for i := 0; i < 200000; i++ { h.Observe(5) }; h.Count(0) => 200000
func (h *Histogram) Observe(v int64) {
	i := len(h.bounds)
	for j := range h.bounds {
		if v <= h.bounds[j] {
			i = j
			break
		}
	}
	h.counts[i]++
}

// Count is the number of samples in bucket i.
//
// Examples:
//
//	New(nil).Count(0) => 0
func (h *Histogram) Count(i int) uint64 { return uint64(h.counts[i]) }

// Buckets is the number of buckets, including the overflow bucket.
//
// Examples:
//
//	New([]int64{10}).Buckets() => 2
func (h *Histogram) Buckets() int { return len(h.counts) }

// Total is the number of samples recorded.
//
// Examples:
//
//	h := New([]int64{1}); h.Observe(0); h.Observe(5); h.Total() => 2
func (h *Histogram) Total() uint64 {
	var total uint64
	for _, c := range h.counts {
		total += uint64(c)
	}
	return total
}

// Merge folds src into h. Both histograms must have the same bounds.
//
// Examples:
//
//	a := New([]int64{10}); b := New([]int64{10}); b.Observe(1); a.Merge(b); a.Count(0) => 1
func (h *Histogram) Merge(src *Histogram) {
	for i := range h.counts {
		h.counts[i] += src.counts[i]
	}
}
