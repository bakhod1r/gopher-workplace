// Package filterinplacebug — Gopher Workplace challenge.
package filterinplacebug

// KeepAbove drops every sample below min, reusing the input's backing array so
// the filter costs no allocation at all. The input slice is consumed: the
// caller must use the returned slice and forget the one it passed in.
//
// Examples:
//
//	KeepAbove([]float64{1, 9, 2, 8}, 5) => [9 8]
//	KeepAbove([]float64{1, 2}, 5)       => []
func KeepAbove(samples []float64, min float64) []float64 {
	// CHANGE CODE BELOW THIS LINE
	kept := samples
	// CHANGE CODE ABOVE THIS LINE

	for _, v := range samples {
		if v >= min {
			kept = append(kept, v)
		}
	}
	return kept
}
