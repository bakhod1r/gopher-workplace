// Package profilepctbasebug — Gopher Workplace challenge.
package profilepctbasebug

import (
	"cmp"
	"fmt"
	"slices"
)

// Entry is one symbol and the value attributed to it in a profile.
type Entry struct {
	Name  string
	Value int64
}

// Report renders the n heaviest entries as "name value pct%", where pct is the
// entry's share of the whole profile, not of the rows shown, rounded to one
// decimal. Entries are ordered heaviest first, ties by name A to Z. A profile
// whose values sum to zero, or n <= 0, renders nothing.
//
// Examples:
//
//	Report([{a 1} {b 3}], 1) => ["b 3 75.0%"]
func Report(entries []Entry, n int) []string {
	if n <= 0 || len(entries) == 0 {
		return []string{}
	}
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b Entry) int {
		if c := cmp.Compare(b.Value, a.Value); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	if n > len(sorted) {
		n = len(sorted)
	}
	shown := sorted[:n]
	var base int64
	// CHANGE CODE BELOW THIS LINE
	for _, e := range shown {
		base += e.Value
	}
	// CHANGE CODE ABOVE THIS LINE
	if base == 0 {
		return []string{}
	}
	out := make([]string, 0, len(shown))
	for _, e := range shown {
		pct := float64(e.Value) * 100 / float64(base)
		out = append(out, fmt.Sprintf("%s %d %.1f%%", e.Name, e.Value, pct))
	}
	return out
}
