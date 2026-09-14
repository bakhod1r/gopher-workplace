// Package diffsignbug — Gopher Workplace challenge.
package diffsignbug

import (
	"cmp"
	"slices"
)

// Change is one row of a profile-to-profile diff. A negative Delta means the
// candidate spends less time than the base: an improvement.
type Change struct {
	Func  string
	Base  int64
	New   int64
	Delta int64
}

// Diff compares two flat profiles over the union of their function names,
// treating a missing side as zero, dropping unchanged rows, and ordering by
// absolute delta descending then name ascending.
//
// Examples:
//
//	Diff({"a":10}, {"a":4}) => [{a 10 4 -6}]
func Diff(base, candidate map[string]int64) []Change {
	names := make(map[string]bool, len(base)+len(candidate))
	for k := range base {
		names[k] = true
	}
	for k := range candidate {
		names[k] = true
	}
	out := make([]Change, 0, len(names))
	for name := range names {
		b, c := base[name], candidate[name]
		// CHANGE CODE BELOW THIS LINE
		delta := b - c
		// CHANGE CODE ABOVE THIS LINE
		if delta == 0 {
			continue
		}
		out = append(out, Change{Func: name, Base: b, New: c, Delta: delta})
	}
	slices.SortFunc(out, func(x, y Change) int {
		if c := cmp.Compare(abs(y.Delta), abs(x.Delta)); c != 0 {
			return c
		}
		return cmp.Compare(x.Func, y.Func)
	})
	return out
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
