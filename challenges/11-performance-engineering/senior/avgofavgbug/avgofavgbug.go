// Package avgofavgbug — Gopher Workplace challenge.
package avgofavgbug

// Batch is one benchmark batch: the number of operations it ran and the total
// nanoseconds they took.
type Batch struct {
	Ops    int64
	TotalN int64
}

// AvgNsPerOp returns the mean nanoseconds per operation across every batch:
// the total time of all batches divided by the total operations of all
// batches. Batches that ran no operations contribute nothing. With no
// operations at all the result is 0.
//
// Examples:
//
//	AvgNsPerOp([{1 100} {99 99}]) => 1.99
func AvgNsPerOp(batches []Batch) float64 {
	var sum float64
	var n int
	for _, b := range batches {
		if b.Ops <= 0 {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		sum += float64(b.TotalN) / float64(b.Ops)
		n++
		// CHANGE CODE ABOVE THIS LINE
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}
