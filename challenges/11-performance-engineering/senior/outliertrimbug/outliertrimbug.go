// Package outliertrimbug — Gopher Workplace challenge.
package outliertrimbug

import "slices"

// Trim returns the samples with the slowest and fastest pct percent removed
// from each end, so the mean that follows is not dragged by a single stalled
// request. pct is clamped to [0, 50); the count trimmed from each end is
// floor(n * pct / 100). The result is a new sorted slice; the input must not
// be reordered.
//
// Examples:
//
//	Trim([1 2 3 4 5 6 7 8 9 10], 10) => [2 3 4 5 6 7 8 9]
func Trim(samples []int64, pct int) []int64 {
	if len(samples) == 0 {
		return []int64{}
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 49 {
		pct = 49
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	n := len(sorted)
	lo := n * pct / 100
	// CHANGE CODE BELOW THIS LINE
	hi := n - lo - 1
	// CHANGE CODE ABOVE THIS LINE
	if hi <= lo {
		return []int64{}
	}
	return sorted[lo:hi]
}
