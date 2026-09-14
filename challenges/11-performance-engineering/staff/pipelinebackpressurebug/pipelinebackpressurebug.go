// Package pipelinebackpressurebug — Gopher Workplace challenge.
package pipelinebackpressurebug

import "sync"

// Stage runs one transform over a stream of items. The transform holds a large
// buffer while it runs, so no more than limit of them may be in flight at
// once — the stage must apply backpressure rather than starting a goroutine
// per item.
type Stage struct {
	limit int
	fn    func(int) int
}

// NewStage returns a Stage running fn with at most limit items in flight.
// limit < 1 is treated as 1.
func NewStage(limit int, fn func(int) int) *Stage {
	if limit < 1 {
		limit = 1
	}
	return &Stage{limit: limit, fn: fn}
}

// Run processes every item and returns the results in input order.
//
// Examples:
//
//	NewStage(2, double).Run([1 2 3]) => [2 4 6], never 3 in flight
func (s *Stage) Run(items []int) []int {
	out := make([]int, len(items))
	var wg sync.WaitGroup
	// CHANGE CODE BELOW THIS LINE
	for i, it := range items {
		wg.Add(1)
		go func(i, it int) {
			defer wg.Done()
			out[i] = s.fn(it)
		}(i, it)
	}
	// CHANGE CODE ABOVE THIS LINE
	wg.Wait()
	return out
}
