// Package movingavgwindowbug — Gopher Workplace challenge.
package movingavgwindowbug

// MovingAvg returns the mean of every full window of w consecutive samples, in
// order, so a run of n samples yields n-w+1 results. A window wider than the
// input, or w <= 0, yields an empty result. It runs in one pass: the window
// sum is carried, not recomputed.
//
// Examples:
//
//	MovingAvg([1 2 3 4], 2) => [1.5 2.5 3.5]
func MovingAvg(samples []float64, w int) []float64 {
	if w <= 0 || len(samples) < w {
		return []float64{}
	}
	var sum float64
	for _, v := range samples[:w] {
		sum += v
	}
	out := make([]float64, 0, len(samples)-w+1)
	out = append(out, sum/float64(w))
	for i := w; i < len(samples); i++ {
		sum += samples[i]
		// CHANGE CODE BELOW THIS LINE
		sum -= samples[i-w+1]
		// CHANGE CODE ABOVE THIS LINE
		out = append(out, sum/float64(w))
	}
	return out
}
