// Package metricsrollup — Gopher Workplace challenge.
package metricsrollup

// RollUp folds raw counter samples into fixed windows, sending one sum per
// window to the writer channel, and closes that channel when the series is
// finished so the remote-write loop terminates. A trailing partial window is
// sent too. A window of zero or less means one sample per window.
//
// Examples:
//
//	samples 1,2,3,4 window 2 => 3, 7, closed
//	samples 1,2,3   window 2 => 3, 3, closed
//	samples (none)  window 2 => closed
func RollUp(samples []int, window int, writer chan int) {
	defer close(writer)

	if window < 1 {
		window = 1
	}

	sum, count := 0, 0
	for _, sample := range samples {
		sum, count = sum+sample, count+1
		if count == window {
			writer <- sum
			sum, count = 0, 0
		}
	}

	if count > 0 {
		writer <- sum
	}

	// CHANGE CODE BELOW THIS LINE
	close(writer)
	// CHANGE CODE ABOVE THIS LINE
}
