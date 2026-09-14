// Package gcpauseoverlapbug — Gopher Workplace challenge.
package gcpauseoverlapbug

import "sort"

// Pause is one stop-the-world interval, half-open: [StartNS, EndNS).
type Pause struct {
	StartNS int64
	EndNS   int64
}

// TotalNS returns the wall-clock time actually spent paused. Pauses reported
// by different sources can overlap or nest, and overlapping time is still only
// one interval of real time — it must not be counted twice.
//
// Examples:
//
//	TotalNS([]Pause{{0, 10}, {5, 20}}) => 20
func TotalNS(pauses []Pause) int64 {
	sorted := append([]Pause(nil), pauses...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].StartNS != sorted[j].StartNS {
			return sorted[i].StartNS < sorted[j].StartNS
		}
		return sorted[i].EndNS < sorted[j].EndNS
	})
	var total, cursor int64
	var start int64
	for _, p := range sorted {
		if p.EndNS <= p.StartNS || p.EndNS <= cursor {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		start = p.StartNS
		// CHANGE CODE ABOVE THIS LINE
		total += p.EndNS - start
		cursor = p.EndNS
	}
	return total
}

// PausePercent returns the share of a window spent paused, as a percentage.
//
// Examples:
//
//	PausePercent([]Pause{{0, 10}}, 100) => 10
func PausePercent(pauses []Pause, windowNS int64) float64 {
	if windowNS <= 0 {
		return 0
	}
	return float64(TotalNS(pauses)) / float64(windowNS) * 100
}

// Longest returns the duration of the longest single pause.
//
// Examples:
//
//	Longest([]Pause{{0, 10}, {5, 20}}) => 15
func Longest(pauses []Pause) int64 {
	var best int64
	for _, p := range pauses {
		if d := p.EndNS - p.StartNS; d > best {
			best = d
		}
	}
	return best
}
