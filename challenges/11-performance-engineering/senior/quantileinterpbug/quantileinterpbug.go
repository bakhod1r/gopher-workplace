// Package quantileinterpbug — Gopher Workplace challenge.
package quantileinterpbug

import (
	"math"
	"slices"
)

// Quantile returns the q-th quantile of the samples, q in [0, 1], using linear
// interpolation between the two neighbouring order statistics: the position is
// q·(n-1) and the result is the weighted blend of the samples either side of
// it. An empty input returns 0. The input must not be reordered.
//
// Examples:
//
//	Quantile([1 2 3 4], 0.5) => 2.5
func Quantile(samples []float64, q float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	q = math.Min(math.Max(q, 0), 1)
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	frac := pos - float64(lo)
	// CHANGE CODE BELOW THIS LINE
	return sorted[lo] + (1-frac)*(sorted[hi]-sorted[lo])
	// CHANGE CODE ABOVE THIS LINE
}
