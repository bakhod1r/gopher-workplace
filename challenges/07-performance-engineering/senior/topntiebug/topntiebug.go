// Package topntiebug — Gopher Workplace challenge.
package topntiebug

import (
	"cmp"
	"slices"
)

// Row is one profile row: a symbol and the value attributed to it.
type Row struct {
	Name  string
	Value int64
}

// TopN returns the n heaviest rows, hottest first. Rows carrying the same
// value are ordered by name, A to Z, so two runs over the same profile print
// the same table. n larger than the input returns every row; n <= 0 returns an
// empty result.
//
// Examples:
//
//	TopN([{a 1} {b 2}], 1) => [{b 2}]
func TopN(rows []Row, n int) []Row {
	if n <= 0 || len(rows) == 0 {
		return []Row{}
	}
	sorted := slices.Clone(rows)
	slices.SortFunc(sorted, func(a, b Row) int {
		if c := cmp.Compare(b.Value, a.Value); c != 0 {
			return c
		}
		// CHANGE CODE BELOW THIS LINE
		return cmp.Compare(b.Name, a.Name)
		// CHANGE CODE ABOVE THIS LINE
	})
	if n > len(sorted) {
		n = len(sorted)
	}
	return sorted[:n]
}
