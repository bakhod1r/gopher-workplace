# Cron Fan-Out

## Intuition

Per-index ownership is usually shown with a scalar slot, but it generalises: a goroutine can own an entire struct element, mutate several of its fields, and still need no synchronisation — as long as no other goroutine touches that element. The runs beneath a job are a second, private tree whose results are tallied by their own parent.

## Approach

1. `results := make([]Result, len(jobs))` — one row per job, in schedule order.
2. Job goroutine: write `results[i].Name` immediately, then return early if `job.Runs <= 0`.
3. Allocate `outcomes := make([]error, job.Runs)` and spawn a goroutine per attempt writing its own slot.
4. `inner.Wait()`, then loop over `outcomes` incrementing `OK` or `Failed`.
5. `wg.Wait()` and return the rows.

## Solution

```go
// Package cronfanout — Gopher Workplace challenge.
package cronfanout

import "sync"

type Job struct {
	Name string
	Runs int
}

type Result struct {
	Name   string
	OK     int
	Failed int
}

func FireJobs(jobs []Job, run func(job string, attempt int) error) []Result {
	results := make([]Result, len(jobs))
	var wg sync.WaitGroup
	for i, job := range jobs {
		wg.Add(1)
		go func(i int, job Job) {
			defer wg.Done()
			results[i].Name = job.Name
			if job.Runs <= 0 {
				return
			}
			outcomes := make([]error, job.Runs)
			var inner sync.WaitGroup
			for attempt := 0; attempt < job.Runs; attempt++ {
				inner.Add(1)
				go func(attempt int) {
					defer inner.Done()
					outcomes[attempt] = run(job.Name, attempt)
				}(attempt)
			}
			inner.Wait()
			for _, err := range outcomes {
				if err != nil {
					results[i].Failed++
					continue
				}
				results[i].OK++
			}
		}(i, job)
	}
	wg.Wait()
	return results
}
```

## Walkthrough

- `mixed_within_one_job` fires `half` four times; attempts 1 and 3 fail, so the row is `{half 2 2}` — the attempt number reaches the worker, which is why the outcome is reproducible.
- `several_jobs_in_order` keeps the rows in schedule order regardless of which job's subtree finishes first.
- `zero_runs_still_reported` shows why `Name` is written before the guard: the early return must not leave an empty row.
- `negative_runs` never calls `run`, and never allocates a negative-length slice — which would panic.
- The call count sums only the positive run counts, proving the guard is real rather than incidental.

## Pitfalls

- Writing `results[i] = Result{...}` after the guard, which leaves paused jobs as blank rows.
- `make([]error, job.Runs)` before the `Runs <= 0` guard: `makeslice: len out of range` for a negative count.
- Counting with atomics from inside the run goroutines — it works, but it is unnecessary once the tally happens after the join.
- Appending rows instead of using `results[i]`, which reports the tick in completion order.
