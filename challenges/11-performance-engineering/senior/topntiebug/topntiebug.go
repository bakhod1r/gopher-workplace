// Package topntiebug — Gopher Workplace challenge.
package topntiebug

import (
	"cmp"
	"slices"
)

// Entry is one row of a top listing.
type Entry struct {
	Func  string
	Value int64
}

// TopN returns the n hottest functions, ordered by value descending and, for
// equal values, by name ascending — because Go randomises map iteration order
// and a report without a total order prints differently on every run.
//
// Examples:
//
//	TopN({"a":3,"b":9,"c":3}, 2) => [{b 9} {a 3}]
func TopN(flat map[string]int64, n int) []Entry {
	entries := make([]Entry, 0, len(flat))
	for fn, v := range flat {
		entries = append(entries, Entry{fn, v})
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		// CHANGE CODE BELOW THIS LINE
		return cmp.Compare(b.Value, a.Value)
		// CHANGE CODE ABOVE THIS LINE
	})
	if n < 0 {
		n = 0
	}
	return entries[:min(n, len(entries))]
}
