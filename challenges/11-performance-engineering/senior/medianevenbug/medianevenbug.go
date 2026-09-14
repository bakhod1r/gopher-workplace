// Package medianevenbug — Gopher Workplace challenge.
package medianevenbug

import "slices"

// Median returns the median latency of the samples. With an odd count that is
// the middle sample; with an even count it is the mean of the two middle
// samples, so the result can fall between two observed values. An empty input
// returns 0. The input slice must not be reordered.
//
// Examples:
//
//	Median([1 2 3 4]) => 2.5
func Median(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	n := len(sorted)
	// CHANGE CODE BELOW THIS LINE
	return sorted[n/2]
	// CHANGE CODE ABOVE THIS LINE
}
