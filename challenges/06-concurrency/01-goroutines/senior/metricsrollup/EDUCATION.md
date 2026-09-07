# Metrics Rollup

## Intuition

`+=` reads a value, adds to it, and writes it back. Between the read and the write another goroutine can do the same, and one of the two additions vanishes. Nothing crashes; the number is just quietly wrong — the worst failure mode a metrics flusher can have.

The fix costs one mutex held for the length of an addition.

## Approach

1. Declare a `sync.Mutex` next to the total.
2. In each goroutine, compute the weight first, outside the lock.
3. Lock, add it to the total, unlock.
4. `wg.Wait()` still guards publication of the finished total.

## Solution

```go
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

	var mu sync.Mutex

	for _, sample := range window {
		wg.Add(1)
		go func(sample int) {
			defer wg.Done()
			weight := weigh(sample)
			mu.Lock()
			total += weight
			mu.Unlock()
		}(sample)
	}

	wg.Wait()
	return total
}
```

## Walkthrough

- The work function is a barrier: every goroutine parks until all have arrived, so the increments genuinely collide.
- At 256 and 512 samples the buggy version loses updates on essentially every run, and the test prints the shortfall.
- `-race` reports the unsynchronised access directly, including on the small cases.
- With the mutex the total is exact for every size, and the barrier proves the work still ran in parallel.

## Pitfalls

- Assuming an `int` add is atomic because it is one line of Go.
- Holding the lock across the work function, which serialises the whole fan-out.
- Swapping to `atomic.AddInt64` but leaving one plain read of the same variable elsewhere.
- Judging correctness by a run that happened to come out right — this bug is a coin flip, not a constant.
