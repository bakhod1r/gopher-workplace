// Package spamscorer — Gopher Workplace challenge.
package spamscorer

import "sync"

// ScoreMessages weighs every sample concurrently and returns the sum of the weights.
// The total must equal the sum of score over every input, no matter how many
// goroutines land on it at once.
//
// Examples:
//
//	ScoreMessages([]int{1, 2, 3}, identity) => 6
//	ScoreMessages([]int{5}, identity)       => 5
//	ScoreMessages(nil, identity)            => 0
func ScoreMessages(messages []int, score func(int) int) int {
	total := 0
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	for _, sample := range messages {
		wg.Add(1)
		go func(sample int) {
			defer wg.Done()
			total += score(sample)
		}(sample)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return total
}
