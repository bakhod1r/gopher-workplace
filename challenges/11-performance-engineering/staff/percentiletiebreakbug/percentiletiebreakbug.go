// Package percentiletiebreakbug — Gopher Workplace challenge.
package percentiletiebreakbug

import (
	"cmp"
	"slices"
)

// Row is one aggregated profile row: a symbol and the sample value charged to
// it.
type Row struct {
	Name  string
	Value float64
}

// PercentileRow reports the row sitting at percentile p (0..100) of rows
// ordered by Value ascending, with ties broken by Name ascending. The answer
// must depend only on the multiset of rows, never on the order they arrive in,
// and rows itself must not be reordered.
//
// Examples:
//
//	PercentileRow([{a 1} {b 2}], 0) => {a 1}, true
func PercentileRow(rows []Row, p float64) (Row, bool) {
	if len(rows) == 0 {
		return Row{}, false
	}
	ordered := make([]Row, len(rows))
	copy(ordered, rows)
	slices.SortFunc(ordered, func(a, b Row) int {
		// CHANGE CODE BELOW THIS LINE
		return cmp.Compare(a.Value, b.Value)
		// CHANGE CODE ABOVE THIS LINE
	})
	idx := int(p / 100 * float64(len(ordered)-1))
	if idx < 0 {
		idx = 0
	}
	if idx > len(ordered)-1 {
		idx = len(ordered) - 1
	}
	return ordered[idx], true
}
