// Package latencyunitbug — Gopher Workplace challenge.
package latencyunitbug

import "time"

// Millis converts each latency to milliseconds, keeping fractional
// milliseconds — a 1500 microsecond request is 1.5, not 1. A nil input returns
// an empty, non-nil slice.
//
// Examples:
//
//	Millis([1500µs]) => [1.5]
func Millis(ds []time.Duration) []float64 {
	out := make([]float64, 0, len(ds))
	for _, d := range ds {
		// CHANGE CODE BELOW THIS LINE
		out = append(out, float64(d/time.Millisecond))
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}
