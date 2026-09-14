// Package contentionrankstablebug — Gopher Workplace challenge.
package contentionrankstablebug

import "sort"

// Site is one contention site from a mutex-profile fixture: where the
// contention happened and how much wait time was attributed to it.
type Site struct {
	Name  string
	Waits int64
}

// Rank orders contention sites from worst to least, breaking ties so that
// the same set of sites always produces the same report whatever order the
// profile happened to deliver them in.
//
// Examples:
//
//	Rank([]Site{{"b", 1}, {"a", 9}})             => [{a 9} {b 1}]
//	Rank([]Site{{"b", 5}, {"a", 5}})             => [{a 5} {b 5}]
//	Rank([]Site{{"a", 5}, {"b", 5}, {"c", 9}})   => [{c 9} {a 5} {b 5}]
func Rank(sites []Site) []Site {
	out := append([]Site(nil), sites...)
	sort.Slice(out, func(i, j int) bool {
		// CHANGE CODE BELOW THIS LINE
		return out[i].Waits > out[j].Waits
		// CHANGE CODE ABOVE THIS LINE
	})
	return out
}

// TopN returns the n worst contention sites in ranked order.
//
// Examples:
//
//	TopN([]Site{{"a", 1}, {"b", 9}}, 1) => [{b 9}]
func TopN(sites []Site, n int) []Site {
	r := Rank(sites)
	return r[:min(n, len(r))]
}

// Names returns just the site names in ranked order.
//
// Examples:
//
//	Names([]Site{{"b", 1}, {"a", 9}}) => ["a" "b"]
func Names(sites []Site) []string {
	r := Rank(sites)
	out := make([]string, len(r))
	for i, s := range r {
		out[i] = s.Name
	}
	return out
}
