// Package ratewindowdivbug — Gopher Workplace challenge.
package ratewindowdivbug

import "sort"

// Event is one observation at a timestamp in nanoseconds. Events are sorted
// by NS ascending.
type Event struct {
	NS int64
}

// CountIn counts the events in the half-open window [fromNS, fromNS+widthNS).
//
// Examples:
//
//	CountIn(events, 0, 100) => events with NS in [0,100)
func CountIn(events []Event, fromNS, widthNS int64) int {
	if widthNS <= 0 {
		return 0
	}
	lo := sort.Search(len(events), func(i int) bool { return events[i].NS >= fromNS })
	hi := sort.Search(len(events), func(i int) bool { return events[i].NS >= fromNS+widthNS })
	return hi - lo
}

// RatePerSec returns the events-per-second rate over that window.
//
// Examples:
//
//	RatePerSec(events, 0, 1_000_000_000) => events in the first second
func RatePerSec(events []Event, fromNS, widthNS int64) float64 {
	if widthNS <= 0 {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	return float64(CountIn(events, fromNS, widthNS)) / float64(widthNS)
	// CHANGE CODE ABOVE THIS LINE
}
