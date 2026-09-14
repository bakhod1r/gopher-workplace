// Package contentionrankstablebug — Gopher Workplace challenge.
package contentionrankstablebug

import "sort"

// Site is one contention site: where a lock was contended and for how long.
type Site struct {
	Name   string
	Nanos  int64
	Blocks int64
}

// Rank orders contention sites worst first: by blocked nanoseconds descending,
// then — because a capture holds thousands of sites blocked for identical
// rounded durations — by name ascending. The ordering must be total, so that
// the same capture always produces a byte-identical report, and re-ranking an
// already ranked report changes nothing.
//
// Rank sorts in place and returns its argument.
//
// Examples:
//
//	Rank([{b 5} {a 5} {c 9}]) => [{c 9} {a 5} {b 5}]
func Rank(sites []Site) []Site {
	// CHANGE CODE BELOW THIS LINE
	sort.Slice(sites, func(i, j int) bool {
		return sites[i].Nanos > sites[j].Nanos
	})
	// CHANGE CODE ABOVE THIS LINE
	return sites
}

// Ordered reports whether sites is in the order Rank must produce.
func Ordered(sites []Site) bool {
	for i := 1; i < len(sites); i++ {
		prev, cur := sites[i-1], sites[i]
		if prev.Nanos != cur.Nanos {
			if prev.Nanos < cur.Nanos {
				return false
			}
			continue
		}
		if prev.Name > cur.Name {
			return false
		}
	}
	return true
}
