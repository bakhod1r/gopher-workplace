// Package quantilebignbug — Gopher Workplace challenge.
package quantilebignbug

import "sort"

// Index returns the zero-based position of the p-quantile inside a sorted run
// of n values, using nearest-rank truncation: floor((n-1) * p).
//
// The query engine calls this on runs of tens of millions of rows, so the
// arithmetic has to be exact at that size, not merely close.
//
// Examples:
//
//	Index(10, 0.5)         => 4
//	Index(1001, 0.99)      => 990
//	Index(20000000, 0.99)  => 19799999
func Index(n int, p float64) int {
	if n <= 0 {
		return 0
	}
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return n - 1
	}
	// CHANGE CODE BELOW THIS LINE
	return int(float32(n-1) * float32(p))
	// CHANGE CODE ABOVE THIS LINE
}

// Of returns the p-quantile of a sorted slice.
//
// Examples:
//
//	Of([]float64{1, 2, 3, 4}, 0.5) => 2
func Of(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[Index(len(sorted), p)]
}

// OfUnsorted sorts a copy of the input and returns its p-quantile.
//
// Examples:
//
//	OfUnsorted([]float64{4, 1, 3, 2}, 0.5) => 2
func OfUnsorted(vals []float64, p float64) float64 {
	c := append([]float64(nil), vals...)
	sort.Float64s(c)
	return Of(c, p)
}

// OfGenerated returns the p-quantile of a synthetic sorted run of n values
// produced by gen, without materialising the run. gen must be non-decreasing.
//
// Examples:
//
//	OfGenerated(10, 0.5, func(i int) float64 { return float64(i) }) => 4
func OfGenerated(n int, p float64, gen func(i int) float64) float64 {
	if n <= 0 {
		return 0
	}
	return gen(Index(n, p))
}
