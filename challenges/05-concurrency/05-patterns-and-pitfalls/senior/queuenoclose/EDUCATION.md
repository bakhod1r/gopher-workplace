# Job Queue Worker Pool

## Intuition

`for i := range queue` has exactly one exit: the channel closing. The feeder sends every index and then returns, leaving the channel open, so all eight workers park on an empty channel that will never carry another value and will never close. `wg.Wait()` waits for goroutines that are waiting for a signal nobody will send.

The give-away is that the work is all *done* — every receipt is in place — and the function still does not return.

## Approach

1. Add `defer close(queue)` as the first statement of the feeder goroutine.
2. `defer` rather than a trailing `close`, so any future early return in the feeder still closes the channel.
3. Nothing else changes: the workers already have the right loop, and disjoint `out[i]` writes keep the ordering lock-free.

## Solution

```go
// Package queuenoclose — Gopher Workplace challenge.
package queuenoclose

import "sync"

// ProcessQueue works through the job queue with a pool of workers and returns
// each job's receipt in queue order.
//
// Examples:
//
//	ProcessQueue(["a" "b"], 2, handle) => ["ok:a" "ok:b"]
//	ProcessQueue(["a"], 4, handle)     => ["ok:a"]
//	ProcessQueue(nil, 2, handle)       => []
func ProcessQueue(jobs []string, workers int, handle func(string) string) []string {
	if len(jobs) == 0 {
		return []string{}
	}
	if workers < 1 {
		workers = 1
	}

	out := make([]string, len(jobs))
	queue := make(chan int)

	go func() {
		defer close(queue)
		for i := range jobs {
			queue <- i
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range queue {
				out[i] = handle(jobs[i])
			}
		}()
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- Every case hangs in the broken version, including `two_jobs` — the defect is structural, not input-dependent. The bounded `process` helper turns that into a named failure rather than a test binary that sits there until the timeout.
- With the close in place, the feeder finishes, the channel closes, all workers' `range` loops end, `wg.Done` fires for each, and `wg.Wait()` returns with `out` fully populated.
- `empty_queue` never builds a pool at all: the guard returns first.
- The 2 000-job case is the reassurance that the fix is about termination, not throughput: the receipts are all in queue order because each index has exactly one writer.

## Pitfalls

- Closing `queue` from the caller after `wg.Wait()`: the wait is what is blocked, so the close is unreachable.
- Closing from a worker: the other workers panic if the feeder is still sending, and the ownership rule is broken.
- Buffering `queue` to `len(jobs)`: the feeder finishes, but the workers still range an unclosed channel — same hang.
- Replacing `range` with a counted loop over `len(jobs)` in each worker: they would each process every job.
