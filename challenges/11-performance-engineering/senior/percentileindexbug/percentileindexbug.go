// Package percentileindexbug — Gopher Workplace challenge.
package percentileindexbug

import (
	"math"
	"slices"
)

// Percentile returns the p-th percentile latency of the samples using the
// nearest-rank method: the smallest sample at or above p percent of the
// ordered data. p is clamped to [0, 100]. An empty input returns 0. The input
// slice must not be reordered.
//
// Examples:
//
//	Percentile([1 2 3 4], 50) => 2
func Percentile(samples []int64, p float64) int64 {
	if len(samples) == 0 {
		return 0
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	// CHANGE CODE BELOW THIS LINE
	idx := int(math.Ceil(p / 100 * float64(len(sorted))))
	// CHANGE CODE ABOVE THIS LINE
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
