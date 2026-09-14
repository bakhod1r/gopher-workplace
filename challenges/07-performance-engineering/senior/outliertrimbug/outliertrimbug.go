// Package outliertrimbug — Gopher Workplace challenge.
package outliertrimbug

import (
	"math"
	"slices"
)

// TrimmedMean averages the samples after discarding the lowest and highest
// pct percent — a symmetric trim, so the estimate is not biased in either
// direction. The count discarded from each end is floor(pct/100 * n). pct is
// clamped into [0,50), no samples gives 0, and the input is not modified.
//
// Examples:
//
//	TrimmedMean([]float64{1, 2, 3, 4, 100}, 20) => 3
func TrimmedMean(samples []float64, pct float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	s := slices.Clone(samples)
	slices.Sort(s)
	pct = min(max(pct, 0), 49.999999)
	k := int(math.Floor(pct / 100 * float64(len(s))))
	if 2*k >= len(s) {
		k = (len(s) - 1) / 2
	}
	// CHANGE CODE BELOW THIS LINE
	kept := s[:len(s)-k]
	// CHANGE CODE ABOVE THIS LINE
	if len(kept) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range kept {
		sum += v
	}
	return sum / float64(len(kept))
}
