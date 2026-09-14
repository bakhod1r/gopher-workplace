// Package gcpauseoverlapbug — Gopher Workplace challenge.
package gcpauseoverlapbug

import (
	"cmp"
	"slices"
)

// Span is one stop-the-world interval in microseconds, half-open: [Start, End).
type Span struct {
	Start int64
	End   int64
}

// PausedMicros returns how long the application was paused in total. Spans can
// overlap — several worker threads report their own view of the same
// stop-the-world — so overlapping time must be counted once. Spans with
// End <= Start are ignored. The input must not be reordered.
//
// Examples:
//
//	PausedMicros([{0 10} {5 15}]) => 15
func PausedMicros(spans []Span) int64 {
	valid := make([]Span, 0, len(spans))
	for _, s := range spans {
		if s.End > s.Start {
			valid = append(valid, s)
		}
	}
	if len(valid) == 0 {
		return 0
	}
	slices.SortFunc(valid, func(a, b Span) int {
		if c := cmp.Compare(a.Start, b.Start); c != 0 {
			return c
		}
		return cmp.Compare(a.End, b.End)
	})
	var total int64
	// CHANGE CODE BELOW THIS LINE
	for _, s := range valid {
		total += s.End - s.Start
	}
	// CHANGE CODE ABOVE THIS LINE
	return total
}
