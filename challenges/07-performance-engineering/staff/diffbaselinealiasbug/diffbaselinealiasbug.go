// Package diffbaselinealiasbug — Gopher Workplace challenge.
package diffbaselinealiasbug

import "sort"

// Profile maps a function name to the nanoseconds attributed to it.
type Profile map[string]int64

// Diff reports current minus baseline for every function in either profile.
// The baseline is read-only: the same baseline is diffed against many
// candidate builds, so Diff must leave it exactly as it found it.
//
// Examples:
//
//	Diff({"a":10}, {"a":15}) => {"a":5}
//	Diff({"a":10}, {}) => {"a":-10}
//	Diff({}, {"b":7}) => {"b":7}
func Diff(baseline, current Profile) Profile {
	// CHANGE CODE BELOW THIS LINE
	out := baseline
	// CHANGE CODE ABOVE THIS LINE
	for fn, v := range current {
		out[fn] = v - baseline[fn]
	}
	for fn, v := range baseline {
		if _, ok := current[fn]; !ok {
			out[fn] = -v
		}
	}
	return out
}

// Regressions lists the functions that got at least threshold nanoseconds
// slower, worst first, ties broken by name.
//
// Examples:
//
//	Regressions({"a":10}, {"a":40}, 20) => ["a"]
func Regressions(baseline, current Profile, threshold int64) []string {
	d := Diff(baseline, current)
	var names []string
	for fn, delta := range d {
		if delta >= threshold {
			names = append(names, fn)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		if d[names[i]] != d[names[j]] {
			return d[names[i]] > d[names[j]]
		}
		return names[i] < names[j]
	})
	return names
}

// TotalDelta is the sum of every per-function delta.
//
// Examples:
//
//	TotalDelta({"a":10}, {"a":15}) => 5
func TotalDelta(baseline, current Profile) int64 {
	var total int64
	for _, v := range Diff(baseline, current) {
		total += v
	}
	return total
}
