// Package histdynamicbucketbug — Gopher Workplace challenge.
package histdynamicbucketbug

// Histogram is a latency histogram over an ascending list of upper bounds.
// A value falls in bucket i when it is at most Bounds[i]; anything above the
// last bound falls in the overflow bucket at index len(Bounds).
//
// The bounds are sorted, which is the whole point: locating a sample's bucket
// must cost O(log buckets), not O(buckets).
type Histogram struct {
	bounds []int64
	counts []int64

	// Comparisons counts the bound comparisons performed while locating
	// buckets. Ingesting n samples must stay proportional to n log buckets.
	Comparisons int
}

// New builds a histogram over the given ascending upper bounds.
//
// Examples:
//
//	New([]int64{10, 20}).Buckets() => 3
func New(bounds []int64) *Histogram {
	return &Histogram{
		bounds: append([]int64(nil), bounds...),
		counts: make([]int64, len(bounds)+1),
	}
}

// Observe records one sample.
//
// Examples:
//
//	h := New([]int64{10, 20}); h.Observe(5); h.Count(0) => 1
//	h := New([]int64{10, 20}); h.Observe(10); h.Count(0) => 1
//	h := New([]int64{10, 20}); h.Observe(99); h.Count(2) => 1
func (h *Histogram) Observe(v int64) {
	h.counts[h.bucketFor(v)]++
}

// bucketFor returns the index of the bucket that v belongs to: the smallest i
// with v <= bounds[i], or len(bounds) if there is none.
func (h *Histogram) bucketFor(v int64) int {
	// CHANGE CODE BELOW THIS LINE
	for i := range h.bounds {
		h.Comparisons++
		if v <= h.bounds[i] {
			return i
		}
	}
	return len(h.bounds)
	// CHANGE CODE ABOVE THIS LINE
}

// Buckets is the number of buckets, including the overflow bucket.
//
// Examples:
//
//	New([]int64{10}).Buckets() => 2
func (h *Histogram) Buckets() int { return len(h.counts) }

// Count is the number of samples in bucket i.
//
// Examples:
//
//	New(nil).Count(0) => 0
func (h *Histogram) Count(i int) int64 { return h.counts[i] }

// Total is the number of samples recorded.
//
// Examples:
//
//	h := New([]int64{1}); h.Observe(0); h.Observe(5); h.Total() => 2
func (h *Histogram) Total() int64 {
	var total int64
	for _, c := range h.counts {
		total += c
	}
	return total
}
