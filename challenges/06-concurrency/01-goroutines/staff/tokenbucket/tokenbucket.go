// Package tokenbucket — Gopher Workplace challenge.
package tokenbucket

import (
	"sync"
	"sync/atomic"
)

// GrantTokens admits requests against a fixed budget of tokens. Every arriving
// request is offered to the bucket by one of workers goroutines, and the bucket
// must hand out exactly capacity tokens however many requests arrive at once —
// the budget is a hard API quota, not a target.
//
// It returns the number of requests admitted.
//
// Examples:
//
//	GrantTokens(10, 3, 2) => 3
//	GrantTokens(2, 10, 4) => 2
//	GrantTokens(10, 0, 4) => 0
func GrantTokens(requests, capacity, workers int) int {
	if requests <= 0 || capacity <= 0 || workers <= 0 {
		return 0
	}

	remaining := int64(capacity)
	var granted int64
	var wg sync.WaitGroup

	chunk := (requests + workers - 1) / workers
	for start := 0; start < requests; start += chunk {
		end := start + chunk
		if end > requests {
			end = requests
		}

		wg.Add(1)
		go func(count int) {
			defer wg.Done()
			for i := 0; i < count; i++ {
				// CHANGE CODE BELOW THIS LINE
				if atomic.LoadInt64(&remaining) <= 0 {
					continue
				}
				atomic.AddInt64(&remaining, -1)
				atomic.AddInt64(&granted, 1)
				// CHANGE CODE ABOVE THIS LINE
			}
		}(end - start)
	}

	wg.Wait()
	return int(granted)
}
