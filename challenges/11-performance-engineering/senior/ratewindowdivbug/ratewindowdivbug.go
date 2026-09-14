// Package ratewindowdivbug — Gopher Workplace challenge.
package ratewindowdivbug

import "time"

// PerSecond returns the number of events per second observed over the window:
// events divided by the window's length in seconds. A window of zero or less
// returns 0.
//
// Examples:
//
//	PerSecond(300, 2*time.Second) => 150
func PerSecond(events int64, window time.Duration) float64 {
	if window <= 0 {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	return float64(events) / float64(window)
	// CHANGE CODE ABOVE THIS LINE
}
