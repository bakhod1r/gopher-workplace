// Package strategyhotpathbug — Gopher Workplace challenge.
package strategyhotpathbug

// Scorer is the scoring strategy applied to every event in a batch.
type Scorer interface {
	Score(value int) int
}

// Weight scores by multiplying.
type Weight struct{ Factor int }

// Score implements Scorer.
func (w Weight) Score(value int) int { return value * w.Factor }

// Clamp scores by capping.
type Clamp struct{ Max int }

// Score implements Scorer.
func (c Clamp) Score(value int) int { return min(value, c.Max) }

// Total scores every value with the strategy and sums the results.
//
// Total runs on the ingest path with batches of tens of thousands of events, so
// its allocation cost must be flat: one more event must not cost one more
// allocation. A nil strategy scores nothing.
//
// Examples:
//
//	Total([1, 2, 3], Weight{Factor: 2}) => 12
//	Total([1, 9, 5], Clamp{Max: 4})     => 9
//	Total(nil, Weight{Factor: 2})       => 0
func Total(values []int, s Scorer) int {
	if s == nil {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	scores := make([]any, 0, len(values))
	for _, v := range values {
		scores = append(scores, s.Score(v))
	}
	total := 0
	for _, sc := range scores {
		total += sc.(int)
	}
	// CHANGE CODE ABOVE THIS LINE
	return total
}
