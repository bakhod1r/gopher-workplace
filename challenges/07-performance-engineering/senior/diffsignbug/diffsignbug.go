// Package diffsignbug — Gopher Workplace challenge.
package diffsignbug

// Delta reports how much a function's cost changed between two profiles.
// A positive delta means the function got more expensive.
type Delta struct {
	Name  string
	Delta int64
}

// DiffFlat compares the flat cost of every function in two profiles and
// returns one Delta per function seen in either of them. A function missing
// from a profile counts as zero there.
//
// Examples:
//
//	before{a:10}, after{a:30} => a:+20
//	before{a:30}, after{a:10} => a:-20
//	before{}, after{a:5}      => a:+5
func DiffFlat(before, after map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(before)+len(after))

	for name := range before {
		// CHANGE CODE BELOW THIS LINE
		out[name] = before[name] - after[name]
		// CHANGE CODE ABOVE THIS LINE
	}
	for name := range after {
		if _, seen := before[name]; seen {
			continue
		}
		out[name] = after[name]
	}
	return out
}

// Regressions returns only the functions that got more expensive.
func Regressions(diff map[string]int64) map[string]int64 {
	out := make(map[string]int64)
	for name, d := range diff {
		if d > 0 {
			out[name] = d
		}
	}
	return out
}
