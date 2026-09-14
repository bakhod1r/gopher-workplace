// Package histmergewidthbug — Gopher Workplace challenge.
package histmergewidthbug

import "slices"

// Hist is a histogram: ascending upper bounds and one count per bound plus a
// final overflow count, so len(Counts) == len(Bounds)+1.
type Hist struct {
	Bounds []float64
	Counts []int64
}

// Merge adds two histograms that share the same bounds. Counts under
// different bucket edges describe different things and cannot be added, so a
// mismatch reports false rather than producing a plausible-looking answer.
// Neither input is modified.
//
// Examples:
//
//	Merge(a, b) => summed histogram, true
func Merge(a, b Hist) (Hist, bool) {
	if len(a.Counts) != len(a.Bounds)+1 || len(b.Counts) != len(b.Bounds)+1 {
		return Hist{}, false
	}
	// CHANGE CODE BELOW THIS LINE
	if len(a.Bounds) != len(b.Bounds) {
		return Hist{}, false
	}
	// CHANGE CODE ABOVE THIS LINE
	out := Hist{Bounds: slices.Clone(a.Bounds), Counts: make([]int64, len(a.Counts))}
	for i := range a.Counts {
		out.Counts[i] = a.Counts[i] + b.Counts[i]
	}
	return out, true
}
