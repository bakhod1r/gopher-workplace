// Package metricsrollup — Gopher Workplace challenge.
package metricsrollup

import "sync"

// RollupMetrics weighs every sample concurrently and returns the sum of the weights.
// The total must equal the sum of weigh over every input, no matter how many
// goroutines land on it at once.
//
// Examples:
//
//	RollupMetrics([]int{1, 2, 3}, identity) => 6
//	RollupMetrics([]int{5}, identity)       => 5
//	RollupMetrics(nil, identity)            => 0
func RollupMetrics(window []int, weigh func(int) int) int {
	total := 0
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	for _, sample := range window {
		wg.Add(1)
		go func(sample int) {
			defer wg.Done()
			total += weigh(sample)
		}(sample)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return total
}
