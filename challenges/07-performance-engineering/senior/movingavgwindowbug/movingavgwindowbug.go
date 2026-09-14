// Package movingavgwindowbug — Gopher Workplace challenge.
package movingavgwindowbug

// Window returns the mean of every n-sample sliding window, so m samples
// produce m-n+1 values. The running sum is maintained incrementally: each
// step adds the entering sample and subtracts the one that just left the
// window.
//
// Examples:
//
//	Window([]float64{1, 2, 3, 4}, 2) => []float64{1.5, 2.5, 3.5}
func Window(samples []float64, n int) []float64 {
	out := make([]float64, 0, max(len(samples)-n+1, 0))
	if n <= 0 || n > len(samples) {
		return out
	}
	sum := 0.0
	for _, v := range samples[:n] {
		sum += v
	}
	out = append(out, sum/float64(n))
	for i := n; i < len(samples); i++ {
		// CHANGE CODE BELOW THIS LINE
		sum += samples[i] - samples[i-n+1]
		// CHANGE CODE ABOVE THIS LINE
		out = append(out, sum/float64(n))
	}
	return out
}
