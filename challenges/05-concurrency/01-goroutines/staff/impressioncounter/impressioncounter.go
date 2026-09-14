// Package impressioncounter — Gopher Workplace challenge.
package impressioncounter

import "sync"

// TallyImpressions splits the impression batch across workers goroutines and
// returns the total billable weight of the batch. Every impression is counted
// exactly once, whatever the scheduler does.
//
// Examples:
//
//	TallyImpressions([]string{"a", "bb"}, length, 2) => 3
//	TallyImpressions(nil, length, 4)                 => 0
//	TallyImpressions(events, length, 0)              => 0
func TallyImpressions(events []string, weight func(string) int64, workers int) int64 {
	if len(events) == 0 || workers <= 0 {
		return 0
	}

	var total int64
	var wg sync.WaitGroup

	chunk := (len(events) + workers - 1) / workers
	for start := 0; start < len(events); start += chunk {
		end := start + chunk
		if end > len(events) {
			end = len(events)
		}

		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			for _, event := range part {
				total += weight(event)
			}
			// CHANGE CODE ABOVE THIS LINE
		}(events[start:end])
	}

	wg.Wait()
	return total
}
