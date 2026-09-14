// Package copyonwritealiasbug — Gopher Workplace challenge.
package copyonwritealiasbug

// Histogram is a copy-on-write latency histogram. The collector keeps writing
// into the live histogram while exporters read snapshots taken earlier, so a
// snapshot must be independent of the histogram it came from.
type Histogram struct {
	buckets []int64
}

// New returns a histogram with n zeroed buckets.
func New(n int) *Histogram { return &Histogram{buckets: make([]int64, n)} }

// Observe adds n to bucket i.
func (h *Histogram) Observe(i int, n int64) { h.buckets[i] += n }

// Bucket reports the count in bucket i.
func (h *Histogram) Bucket(i int) int64 { return h.buckets[i] }

// Len reports the number of buckets.
func (h *Histogram) Len() int { return len(h.buckets) }

// Snapshot returns an independent histogram holding the current counts.
// Writes to the snapshot must not be visible through the original, and writes
// to the original must not be visible through the snapshot. The cost must be
// one copy of the bucket table, not one allocation per bucket.
//
// Examples:
//
//	h := New(2); h.Observe(0, 1); s := h.Snapshot(); h.Observe(0, 1)
//	=> s.Bucket(0) == 1, h.Bucket(0) == 2
func (h *Histogram) Snapshot() *Histogram {
	// CHANGE CODE BELOW THIS LINE
	return &Histogram{buckets: h.buckets[:len(h.buckets):len(h.buckets)]}
	// CHANGE CODE ABOVE THIS LINE
}
