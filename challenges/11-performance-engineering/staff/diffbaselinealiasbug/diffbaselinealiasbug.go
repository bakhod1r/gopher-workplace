// Package diffbaselinealiasbug — Gopher Workplace challenge.
package diffbaselinealiasbug

// Diff reports the per-symbol change between a baseline profile and a later
// one: for every symbol in either map, after[symbol] - base[symbol]. The
// baseline is kept by the caller and compared against many later captures, so
// Diff must leave both of its arguments exactly as it found them.
//
// Examples:
//
//	Diff({"a": 10}, {"a": 14}) => {"a": 4}
//	Diff({"a": 10}, {})        => {"a": -10}
func Diff(base, after map[string]int64) map[string]int64 {
	// CHANGE CODE BELOW THIS LINE
	delta := base
	// CHANGE CODE ABOVE THIS LINE
	for k, v := range base {
		delta[k] = -v
	}
	for k, v := range after {
		delta[k] += v
	}
	return delta
}

// Regressions counts the symbols in a diff that got more expensive.
func Regressions(delta map[string]int64) int {
	n := 0
	for _, v := range delta {
		if v > 0 {
			n++
		}
	}
	return n
}
