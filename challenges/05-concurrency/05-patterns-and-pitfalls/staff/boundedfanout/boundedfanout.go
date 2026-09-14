// Package boundedfanout — Gopher Workplace challenge.
package boundedfanout

import "sync"

// Process runs do over every item and returns the results in item order.
//
// do calls a downstream service that has a hard concurrency ceiling: limit is
// what this service is allowed to have in flight, and exceeding it does not slow
// this service down — it gets this service throttled for everybody.
//
// The item count comes from a customer-supplied batch, so it is not bounded by
// anything this code controls.
//
// Examples:
//
//	Process(items, 8, do)  => one result per item, at most 8 calls in flight
func Process(items []int, limit int, do func(item int) int) []int {
	out := make([]int, len(items))

	var wg sync.WaitGroup
	// CHANGE CODE BELOW THIS LINE
	for i, item := range items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = do(item)
		}()
	}
	// CHANGE CODE ABOVE THIS LINE
	wg.Wait()

	return out
}
