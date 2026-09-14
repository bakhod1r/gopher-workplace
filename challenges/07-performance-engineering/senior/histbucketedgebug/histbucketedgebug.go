// Package histbucketedgebug — Gopher Workplace challenge.
package histbucketedgebug

// Histogram counts samples into n buckets of the given width starting at 0,
// plus a final overflow bucket for everything at or above n*width — so the
// result has n+1 entries. Buckets are half-open: a sample landing exactly on
// a boundary belongs to the upper bucket. Negative samples are dropped.
//
// Examples:
//
//	Histogram([]float64{0, 5, 15}, 10, 1) => []int64{2, 1}
func Histogram(samples []float64, width float64, n int) []int64 {
	if width <= 0 || n <= 0 {
		return []int64{}
	}
	out := make([]int64, n+1)
	for _, v := range samples {
		if v < 0 {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		i := int(v/width + 0.5)
		// CHANGE CODE ABOVE THIS LINE
		if i > n {
			i = n
		}
		out[i]++
	}
	return out
}
