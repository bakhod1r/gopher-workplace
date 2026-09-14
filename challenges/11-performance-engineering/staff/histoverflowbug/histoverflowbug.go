// Package histoverflowbug — Gopher Workplace challenge.
package histoverflowbug

// Hist is a size histogram taken from a heap profile. Bucket i counted
// counts[i] allocations of sizes[i] bytes each. Both are 32-bit because the
// profile wire format stores them that way: a single bucket never holds more
// than four billion objects, and no object is larger than four gigabytes.
type Hist struct {
	sizes  []uint32
	counts []uint32
}

// New returns a histogram over the given per-bucket object sizes and counts.
// The two slices must be the same length.
func New(sizes, counts []uint32) *Hist {
	return &Hist{sizes: sizes, counts: counts}
}

// TotalBytes reports how many bytes the whole histogram accounts for: the sum
// of count times object size across every bucket. A capture of a multi-gigabyte
// heap sums to far more than any single bucket, so the total is reported as a
// uint64.
//
// Examples:
//
//	New([16 64], [2 1]).TotalBytes() => 96
func (h *Hist) TotalBytes() uint64 {
	// CHANGE CODE BELOW THIS LINE
	var total uint32
	for i, c := range h.counts {
		total += c * h.sizes[i]
	}
	return uint64(total)
	// CHANGE CODE ABOVE THIS LINE
}

// TotalObjects reports how many objects the histogram counted.
func (h *Hist) TotalObjects() uint64 {
	var n uint64
	for _, c := range h.counts {
		n += uint64(c)
	}
	return n
}

// Buckets reports how many buckets the histogram holds.
func (h *Hist) Buckets() int { return len(h.counts) }
