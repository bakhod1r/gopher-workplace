# Graceful Queue Drain

## Intuition

"Stop now" and "stop taking new work" are different orders, and this code gives both. The feeder's check is the graceful one: a job that was never enqueued is honestly reported as `Skipped`. The worker's check is the abrupt one, and it fires on jobs that have *already been accepted* — they are dropped without being handled and without being recorded, so they exist in neither list.

The queue here is filled up front, which makes the damage total: once the signal lands, every job still in the buffer is discarded.

## Approach

1. Delete the shutdown check from the worker loop.
2. The workers then drain the queue to the end — which is exactly what "finish the in-flight work" means.
3. Termination is unaffected: `close(queue)` after the fill loop is what ends every worker's `range`, and the feeder's own check is what makes shutdown take effect.

## Solution

```go
// Package drainskipsinflight — Gopher Workplace challenge.
package drainskipsinflight

import "sync"

// DrainReport accounts for every job the drain saw: the ones the workers
// finished, and the ones the feeder never handed out.
type DrainReport struct {
	Done    []string
	Skipped []string
}

// DrainQueue works through the queue with a pool of workers and stops
// gracefully when shutdown is closed: the feeder stops handing out new jobs,
// and every job already taken by a worker is finished.
//
// Every job must end up in exactly one of the two report slices — an operator
// re-queues Skipped after the deploy, so a job that appears in neither is lost
// work.
//
// Examples:
//
//	DrainQueue(open shutdown, ["a" "b"], 2, handle)   => {["ok:a" "ok:b"] []}
//	DrainQueue(closed shutdown, ["a"], 2, handle)     => {[] ["a"]}
//	DrainQueue(open shutdown, nil, 2, handle)         => {[] []}
func DrainQueue(shutdown <-chan struct{}, jobs []string, workers int, handle func(string) string) DrainReport {
	done := []string{}
	skipped := []string{}
	if len(jobs) == 0 {
		return DrainReport{Done: done, Skipped: skipped}
	}
	if workers < 1 {
		workers = 1
	}

	// The queue is filled up front: everything in it has been handed out.
	queue := make(chan string, len(jobs))

	var mu sync.Mutex
	for _, job := range jobs {
		select {
		case <-shutdown:
			skipped = append(skipped, job)
		default:
			queue <- job
		}
	}
	close(queue)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range queue {
				out := handle(job)
				mu.Lock()
				done = append(done, out)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	sortStrings(done)
	sortStrings(skipped)
	return DrainReport{Done: done, Skipped: skipped}
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
```

## Walkthrough

- `full_run` and `shutdown_before_start` both pass in the broken version. With the signal already closed, the feeder enqueues nothing, so the worker's extra check never fires and the report looks perfect.
- `TestDrainQueueAccountsForEveryJob` closes the signal from inside the first `handle` call, which is the realistic case: the deploy lands mid-drain. In the broken version the remaining 399 buffered jobs hit the worker's check and vanish — not handled, not skipped — and the invariant assertion names the count.
- With the check removed, the four workers drain the buffer to the end, `Done` holds all 400, and `Skipped` is empty. Shutdown still has an effect in the general case: it is the feeder that honours it.
- The feeder's non-blocking `select` with `default` is what makes `shutdown_before_start` deterministic — without the `default`, a ready channel and a ready buffer would be chosen at random.

## Pitfalls

- Recording the dropped job in `Skipped` from the worker instead of removing the check: the accounting is restored, but the operator now re-runs work that a worker may have half-completed.
- Making the workers exit on shutdown with `return`: the same loss, and the rest of the buffered queue goes with it.
- Draining but ignoring the result: the job is marked done without being done.
- Testing only with the signal closed before the call: guarantees the defect ships.
