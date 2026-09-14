// Package percentileindexbug — Gopher Workplace challenge.
package percentileindexbug

import (
	"math"
	"slices"
)

// Percentile returns the p-th percentile by nearest rank: sort ascending and
// take the sample at rank ceil(p/100 * n), counting from 1. p is clamped into
// [0,100], no samples gives 0, and the input is not modified.
//
// Examples:
//
//	Percentile([]float64{1, 2, 3, 4}, 50) => 2
func Percentile(samples []float64, p float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	s := slices.Clone(samples)
	slices.Sort(s)
	p = min(max(p, 0), 100)
	// CHANGE CODE BELOW THIS LINE
	idx := int(math.Ceil(p / 100 * float64(len(s))))
	// CHANGE CODE ABOVE THIS LINE
	idx = min(max(idx, 0), len(s)-1)
	return s[idx]
}
