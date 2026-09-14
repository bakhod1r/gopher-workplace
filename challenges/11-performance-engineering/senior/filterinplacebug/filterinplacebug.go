// Package filterinplacebug — Gopher Workplace challenge.
package filterinplacebug

// Entry is one row of a profile listing.
type Entry struct {
	Func  string
	Value int64
}

// Filter drops the rows below minPct percent of total — pprof's -nodefraction
// — preserving order and leaving the caller's slice untouched, because the
// caller still needs the unfiltered profile for the other views.
//
// Examples:
//
//	Filter([{a 50} {b 1}], 100, 5) => [{a 50}]
func Filter(entries []Entry, total int64, minPct float64) []Entry {
	// CHANGE CODE BELOW THIS LINE
	out := entries[:0]
	// CHANGE CODE ABOVE THIS LINE
	if total <= 0 {
		return out
	}
	cut := float64(total) * minPct / 100
	for _, e := range entries {
		if float64(e.Value) >= cut {
			out = append(out, e)
		}
	}
	return out
}
