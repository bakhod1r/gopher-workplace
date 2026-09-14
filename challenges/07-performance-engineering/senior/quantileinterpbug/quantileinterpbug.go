// Package quantileinterpbug — Gopher Workplace challenge.
package quantileinterpbug

import (
	"math"
	"slices"
)

// Interpolated returns the p-th percentile with linear interpolation between
// neighbouring ranks. With n sorted samples the zero-based position is
// (n-1) * p/100: p0 lands on the first sample and p100 on the last. p is
// clamped into [0,100], no samples gives 0, and the input is not modified.
//
// Examples:
//
//	Interpolated([]float64{1, 2, 3, 4}, 50) => 2.5
func Interpolated(samples []float64, p float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	s := slices.Clone(samples)
	slices.Sort(s)
	p = min(max(p, 0), 100)
	// CHANGE CODE BELOW THIS LINE
	pos := float64(len(s)) * p / 100
	// CHANGE CODE ABOVE THIS LINE
	lo := int(math.Floor(pos))
	if lo >= len(s)-1 {
		return s[len(s)-1]
	}
	return s[lo] + (s[lo+1]-s[lo])*(pos-float64(lo))
}
