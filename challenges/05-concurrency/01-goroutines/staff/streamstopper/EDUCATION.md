# Stream Stopper

## Intuition

The tempting reasoning is: it is a single flag, the write is a single machine store, the worst that can happen is that a worker handles one extra record. Every step of that is wrong under the Go memory model.

There is no happens-before edge between the write of `stop` and any other worker's read of it. That has two consequences. The obvious one is a data race, which `-race` reports and which makes the whole program's behaviour undefined. The less obvious one is that the compiler is entitled to notice that nothing inside the loop can change `stop`, hoist the load out, and keep it in a register — so the worker never sees the flag change, no matter how long it runs. That is not a hypothetical: it is the standard optimisation that turns "one extra record" into "the drain never stops".

`atomic.LoadInt32` and `atomic.StoreInt32` fix both halves at once. They establish the ordering, and they force the compiler to actually re-read memory.

## Approach

1. Read the flag with `atomic.LoadInt32(&stop)`.
2. Set it with `atomic.StoreInt32(&stop, 1)`.
3. Nothing else changes — the counter was already atomic, and the queue/`close`/`Wait` shutdown is already correct.

## Solution

```go
// Package streamstopper — Gopher Workplace challenge.
package streamstopper

import (
	"sync"
	"sync/atomic"
)

// DrainStream hands records to workers goroutines until the pipeline asks to
// stop. handle returns false when the downstream sink has rejected the record
// and the whole drain must wind down; from that moment no worker may pick up
// another record.
//
// It returns how many records were handled.
//
// Examples:
//
//	DrainStream(records, 4, alwaysOK)    => len(records)
//	DrainStream(records, 4, stopsAtHalf) => about half of them
//	DrainStream(nil, 4, alwaysOK)        => 0
func DrainStream(records []string, workers int, handle func(string) bool) int {
	if len(records) == 0 || workers <= 0 {
		return 0
	}

	var stop int32
	var handled int64
	var wg sync.WaitGroup

	queue := make(chan string)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for record := range queue {
				if atomic.LoadInt32(&stop) != 0 {
					continue
				}
				atomic.AddInt64(&handled, 1)
				if !handle(record) {
					atomic.StoreInt32(&stop, 1)
				}
			}
		}()
	}

	for _, record := range records {
		queue <- record
	}
	close(queue)

	wg.Wait()
	return int(handled)
}
```

## Walkthrough

- Every single-worker case passes with the bug in place. One goroutine reading and writing its own variable is never a race, and the compiler cannot hoist a load past a store it can see.
- `TestDrainStreamUnderLoad` runs 32 workers over 200,000 records with the sink rejecting at record 1,000. Under `-race` the detector reports the write to `stop` against the concurrent reads and fails the test outright — that is the graded signal, and it is the only tool that finds this class of defect reliably.
- The behavioural assertion is deliberately loose: workers already inside `handle` when the flag is set will finish their record, so the drain stops *somewhere* after 1,000 and well before 200,000. Asserting an exact number here would be asserting a scheduling order, which is not a property the code has.
- After the fix, the load is a real memory read on every iteration and the store is ordered against it, so the stop propagates to every worker.

## Pitfalls

- Reading with `atomic.Load` but writing plainly, or the reverse. One atomic side does not make the pair ordered; both accesses must be atomic.
- Reaching for a mutex around the flag. Correct, and it serialises 32 workers on every record for the sake of one bit — this is exactly what atomics are for.
- Using a `chan struct{}` closed on stop and `select`ing on it with a `default`. Also correct, and a good idiom when the signal must also wake a blocked worker.
- Assuming a benign race exists. There is no such category in the memory model; "benign" only ever means "has not bitten yet on this compiler and this architecture".
- Asserting an exact handled count under concurrency. Workers already in flight legitimately finish, so the test would be asserting the scheduler's behaviour rather than the program's.
