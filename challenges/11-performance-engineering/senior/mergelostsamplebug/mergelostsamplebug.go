// Package mergelostsamplebug — Gopher Workplace challenge.
package mergelostsamplebug

import (
	"cmp"
	"slices"
)

// Entry is one symbol and the value attributed to it in a profile.
type Entry struct {
	Name  string
	Value int64
}

// Merge combines profiles collected from several runs into one. A symbol seen
// in more than one profile carries the sum of its values; a symbol seen once
// keeps its own. Entries come back heaviest first, ties by name A to Z.
//
// Examples:
//
//	Merge([[{a 1}], [{a 2}]]) => [{a 3}]
func Merge(profiles [][]Entry) []Entry {
	totals := make(map[string]int64)
	for _, p := range profiles {
		for _, e := range p {
			// CHANGE CODE BELOW THIS LINE
			totals[e.Name] = e.Value
			// CHANGE CODE ABOVE THIS LINE
		}
	}
	out := make([]Entry, 0, len(totals))
	for n, v := range totals {
		out = append(out, Entry{n, v})
	}
	slices.SortFunc(out, func(a, b Entry) int {
		if c := cmp.Compare(b.Value, a.Value); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}
