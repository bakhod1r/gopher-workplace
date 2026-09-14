// Package mergelostsamplebug — Gopher Workplace challenge.
package mergelostsamplebug

// Profile is one collected profile: per-function values and the number of
// samples behind them.
type Profile struct {
	Flat    map[string]int64
	Samples int64
}

// Merge combines profiles from several machines or several runs into one,
// summing both the per-function values and the sample counts. The merged
// total must equal the sum of the inputs' totals, and no input may be
// modified.
//
// Examples:
//
//	Merge([{Flat:{"a":1}, Samples:1}, {Flat:{"a":2}, Samples:1}]) => {{"a":3}, 2}
func Merge(profiles []Profile) Profile {
	out := Profile{Flat: make(map[string]int64)}
	for _, p := range profiles {
		out.Samples += p.Samples
		for fn, v := range p.Flat {
			// CHANGE CODE BELOW THIS LINE
			out.Flat[fn] = v
			// CHANGE CODE ABOVE THIS LINE
		}
	}
	return out
}

// Total returns the sum of every value in a profile.
//
// Examples:
//
//	Total(Profile{Flat: map[string]int64{"a": 1, "b": 2}}) => 3
func Total(p Profile) int64 {
	var total int64
	for _, v := range p.Flat {
		total += v
	}
	return total
}
