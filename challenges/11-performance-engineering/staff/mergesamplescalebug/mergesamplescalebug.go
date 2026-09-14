// Package mergesamplescalebug — Gopher Workplace challenge.
package mergesamplescalebug

// Profile is one CPU capture. Counts holds the number of samples charged to
// each stack, and PeriodNanos is how much CPU time one sample stands for —
// the reciprocal of the sampling rate the capture ran at. A capture taken at
// 100 Hz has a period of 10,000,000 ns; one taken at 1000 Hz has 1,000,000.
type Profile struct {
	PeriodNanos int64
	Counts      map[string]int64
}

// Merge combines captures taken at different sampling rates into one profile
// expressed in nanoseconds of CPU time per stack. A raw sample count means
// nothing on its own: it has to be converted through the period of the capture
// it came from before captures can be added together.
//
// Examples:
//
//	Merge([{10ms, {a:3}} {1ms, {a:5}}]) => {a: 35000000}
func Merge(profiles []Profile) map[string]int64 {
	total := make(map[string]int64)
	for _, p := range profiles {
		for stack, count := range p.Counts {
			// CHANGE CODE BELOW THIS LINE
			total[stack] += count
			// CHANGE CODE ABOVE THIS LINE
		}
	}
	return total
}

// TotalNanos reports the CPU time a merged profile accounts for.
func TotalNanos(merged map[string]int64) int64 {
	var t int64
	for _, v := range merged {
		t += v
	}
	return t
}
