// Package medianevenbug — Gopher Workplace challenge.
package medianevenbug

import "slices"

// Median returns the middle value of the samples: for an odd count the middle
// sample, and for an even count the mean of the two middle samples. No
// samples gives 0, and the input is not modified.
//
// Examples:
//
//	Median([]float64{1, 2, 3, 4}) => 2.5
func Median(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	s := slices.Clone(samples)
	slices.Sort(s)
	mid := len(s) / 2
	if len(s)%2 == 1 {
		return s[mid]
	}
	// CHANGE CODE BELOW THIS LINE
	return s[mid]
	// CHANGE CODE ABOVE THIS LINE
}

// MedianAbsoluteDeviation returns the median of the absolute deviations from
// the median — a spread estimate that outliers cannot inflate.
//
// Examples:
//
//	MedianAbsoluteDeviation([]float64{1, 2, 3, 4}) => 1
func MedianAbsoluteDeviation(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	med := Median(samples)
	dev := make([]float64, 0, len(samples))
	for _, v := range samples {
		d := v - med
		if d < 0 {
			d = -d
		}
		dev = append(dev, d)
	}
	return Median(dev)
}
