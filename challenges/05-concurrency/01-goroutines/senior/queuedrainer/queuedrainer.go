// Package queuedrainer — Gopher Workplace challenge.
package queuedrainer

// DrainQueues runs drain over every item on its own goroutine and returns the
// sum of the counts each one reports. Exactly one value arrives per item, and
// the collector must take exactly that many.
//
// Examples:
//
//	DrainQueues([]string{"aa", "b"}, length) => 3
//	DrainQueues([]string{"x"}, length)       => 1
//	DrainQueues(nil, length)                 => 0
func DrainQueues(queues []string, drain func(string) int) int {
	if len(queues) == 0 {
		return 0
	}

	counts := make(chan int)
	for _, item := range queues {
		go func(item string) {
			counts <- drain(item)
		}(item)
	}

	total := 0
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i <= len(queues); i++ {
		total += <-counts
	}
	// CHANGE CODE ABOVE THIS LINE
	return total
}
