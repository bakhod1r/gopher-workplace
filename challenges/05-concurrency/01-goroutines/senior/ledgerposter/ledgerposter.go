// Package ledgerposter — Gopher Workplace challenge.
package ledgerposter

import "sync"

// PostEntries weighs every sample concurrently and returns the sum of the weights.
// The total must equal the sum of post over every input, no matter how many
// goroutines land on it at once.
//
// Examples:
//
//	PostEntries([]int{1, 2, 3}, identity) => 6
//	PostEntries([]int{5}, identity)       => 5
//	PostEntries(nil, identity)            => 0
func PostEntries(entries []int, post func(int) int) int {
	total := 0
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	for _, sample := range entries {
		wg.Add(1)
		go func(sample int) {
			defer wg.Done()
			total += post(sample)
		}(sample)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return total
}
