// Package allocceilingbug — Gopher Workplace challenge.
package allocceilingbug

// Sample is one metric reading routed to a bucket.
type Sample struct {
	Bucket int
	Value  int64
}

// Aggregator folds samples into a fixed number of buckets. It owns one
// scratch slice that every Aggregate call reuses, so a hot ingest loop does
// not allocate per call.
type Aggregator struct {
	n    int
	sums []int64
}

// NewAggregator builds an aggregator over n buckets.
//
// Examples:
//
//	NewAggregator(4).Buckets() => 4
func NewAggregator(n int) *Aggregator {
	if n < 1 {
		n = 1
	}
	return &Aggregator{n: n, sums: make([]int64, n)}
}

// Buckets reports how many buckets the aggregator folds into.
func (a *Aggregator) Buckets() int { return a.n }

// Aggregate sums every sample into its bucket and returns the bucket totals.
//
// The returned slice is a view into the aggregator's own scratch buffer: it
// is valid until the next Aggregate call, and callers that need to keep it
// must copy it. That contract is what lets a hot loop run without allocating.
//
// Examples:
//
//	NewAggregator(2).Aggregate([]Sample{{0, 5}, {1, 7}})        => [5 7]
//	NewAggregator(2).Aggregate([]Sample{{0, 5}, {2, 7}})        => [12 0]
//	NewAggregator(3).Aggregate(nil)                             => [0 0 0]
func (a *Aggregator) Aggregate(samples []Sample) []int64 {
	// CHANGE CODE BELOW THIS LINE
	sums := make([]int64, a.n)
	// CHANGE CODE ABOVE THIS LINE
	for _, s := range samples {
		b := s.Bucket % a.n
		if b < 0 {
			b += a.n
		}
		sums[b] += s.Value
	}
	return sums
}

// Total sums every bucket for one batch of samples.
//
// Examples:
//
//	NewAggregator(2).Total([]Sample{{0, 5}, {1, 7}}) => 12
func (a *Aggregator) Total(samples []Sample) int64 {
	var total int64
	for _, v := range a.Aggregate(samples) {
		total += v
	}
	return total
}

// Busiest returns the index of the bucket with the largest total, or -1 when
// there are no samples. Ties go to the lowest index.
//
// Examples:
//
//	NewAggregator(3).Busiest([]Sample{{0, 1}, {2, 9}}) => 2
func (a *Aggregator) Busiest(samples []Sample) int {
	if len(samples) == 0 {
		return -1
	}
	sums := a.Aggregate(samples)
	best := 0
	for i := 1; i < len(sums); i++ {
		if sums[i] > sums[best] {
			best = i
		}
	}
	return best
}
