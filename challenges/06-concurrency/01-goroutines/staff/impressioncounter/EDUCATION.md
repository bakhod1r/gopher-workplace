# Impression Counter

## Intuition

`total += weight(event)` looks atomic because it is one line of Go. It is three machine steps — load, add, store — and nothing stops two workers from loading the same value, adding their own weight, and storing on top of each other. One of the two additions is simply gone.

The Go memory model does not describe this as "sometimes wrong"; it describes it as *undefined*. `wg.Wait()` creates a happens-before edge between each worker and the caller, which is why the final read is fine — but it says nothing about how the workers are ordered against *each other* while they run.

The staff-level half is what you replace it with. Making every increment atomic is correct and slow: one cache line ping-pongs between all 32 cores, 200,000 times. Each worker owns a local accumulator on its own stack and publishes once.

## Approach

1. Give each worker a local `int64` on its own stack.
2. Sum the worker's slice into that local — no sharing, no synchronisation, full speed.
3. Publish once with `atomic.AddInt64(&total, local)`.
4. `wg.Wait()` still orders the final read after every publish.

## Solution

```go
// Package impressioncounter — Gopher Workplace challenge.
package impressioncounter

import (
	"sync"
	"sync/atomic"
)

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
			var local int64
			for _, event := range part {
				local += weight(event)
			}
			atomic.AddInt64(&total, local)
		}(events[start:end])
	}

	wg.Wait()
	return total
}
```

## Walkthrough

- The table cases pass either way: with one worker, or with a batch small enough that the workers never overlap, the race never materialises. That is exactly why this bug reaches production.
- `TestTallyImpressionsUnderLoad` feeds 200,000 impressions to 2, 8 and 32 workers. The lost updates show up as a total that is *low*, by a different amount each run.
- Under `-race` the failure is unambiguous long before the assertion: the detector reports a write to `total` by one goroutine racing a read by another, with both stacks.
- After the fix each worker performs exactly one atomic add — 32 contended operations instead of 200,000 — and the sum is exact.

## Pitfalls

- Moving `atomic.AddInt64` into the inner loop: correct, race-free, and it serialises the workers on one cache line. The parallelism stops paying for itself, which at staff level is still a defect.
- Guarding `total` with a `sync.Mutex` per event — same contention, plus the lock.
- Assuming `int64` writes are atomic "because the CPU does 64-bit stores". Atomicity of the store is not the issue; the missing happens-before edge and the lost read-modify-write are.
- Believing `wg.Wait()` fixes it. It orders workers against the *caller*, not against each other.
- Reading `total` inside a worker "just to log it" — that read is racy too.
