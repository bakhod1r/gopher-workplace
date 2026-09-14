// Package labelcardinalitybug — Gopher Workplace challenge.
package labelcardinalitybug

// MaxSeries is how many distinct label values may be given their own series.
const MaxSeries = 8

// Other is the label every value past the cardinality limit is folded into.
const Other = "other"

// Sample is one observation tagged with a label value taken from the request —
// a route template, a tenant, or anything else the caller chose.
type Sample struct {
	Label string
	Value int64
}

// Aggregate sums the samples per label value under a fixed cardinality budget.
// Label values are admitted in first-seen order until MaxSeries of them have
// their own series; every label value seen after that is folded into Other, so
// the returned map never holds more than MaxSeries+1 entries however many
// distinct label values the input carries. No value is dropped: the sum over
// the returned map equals the sum over the input.
//
// Examples:
//
//	Aggregate([{a 1} {b 2} {a 3}]) => {a:4, b:2}
func Aggregate(samples []Sample) map[string]int64 {
	out := make(map[string]int64, MaxSeries+1)
	admitted := 0
	for _, s := range samples {
		// CHANGE CODE BELOW THIS LINE
		key := s.Label
		if _, seen := out[key]; !seen {
			admitted++
		}
		// CHANGE CODE ABOVE THIS LINE
		out[key] += s.Value
	}
	return out
}
