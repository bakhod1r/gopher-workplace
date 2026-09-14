// Package histmergewidthbug — Gopher Workplace challenge.
package histmergewidthbug

import "errors"

// ErrWidth reports that two histograms do not share a bucket layout and so
// cannot be merged bucket by bucket.
var ErrWidth = errors.New("histogram bucket widths differ")

// Hist is a fixed-width histogram: bucket i covers [i*Width, (i+1)*Width).
type Hist struct {
	Width  int64
	Counts []int
}

// Merge adds b into a bucket by bucket and returns the result. The two
// histograms must share the same bucket width; if they do not, the counts are
// not comparable and Merge reports ErrWidth. A shorter Counts slice is treated
// as zero-padded. Neither input is modified.
//
// Examples:
//
//	Merge({10,[1 2]}, {10,[3]}) => {10,[4 2]}
func Merge(a, b Hist) (Hist, error) {
	// CHANGE CODE BELOW THIS LINE
	if len(a.Counts) != len(b.Counts) {
		// CHANGE CODE ABOVE THIS LINE
		return Hist{}, ErrWidth
	}
	n := len(a.Counts)
	if len(b.Counts) > n {
		n = len(b.Counts)
	}
	out := Hist{Width: a.Width, Counts: make([]int, n)}
	for i := range out.Counts {
		if i < len(a.Counts) {
			out.Counts[i] += a.Counts[i]
		}
		if i < len(b.Counts) {
			out.Counts[i] += b.Counts[i]
		}
	}
	return out, nil
}
