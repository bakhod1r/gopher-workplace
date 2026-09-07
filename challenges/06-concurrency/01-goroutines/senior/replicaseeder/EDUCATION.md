# Replica Seeder

## Intuition

A semaphore only bounds what happens *between* acquire and release. Here the permit is taken and given straight back, then the work runs unprotected — so all N goroutines call the downstream service at once and the buffered channel achieves nothing but a little traffic of its own.

The pool is not a counter you touch; it is a gate you stand inside.

## Approach

1. Acquire with `sem <- struct{}{}` before the work.
2. Release with `defer func() { <-sem }()` so the permit comes back on every exit path.
3. Run the work function between the two.
4. `wg.Wait()` still gates the return; the semaphore only shapes the concurrency.

## Solution

```go
// Package replicaseeder — Gopher Workplace challenge.
package replicaseeder

import "sync"

// SeedReplicas processes every item concurrently but never runs more than limit of
// them at the same time; the semaphore is the budget for the downstream
// service. A limit below one is treated as one. Results keep input order.
//
// Examples:
//
//	SeedReplicas([]string{"a", "b"}, 1, ok)  => [<nil> <nil>]
//	SeedReplicas([]string{"bad"}, 4, f)      => [errFailed]
//	SeedReplicas(nil, 4, ok)                 => []
func SeedReplicas(replicas []string, limit int, seed func(string) error) []error {
	if limit < 1 {
		limit = 1
	}
	errs := make([]error, len(replicas))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for i, item := range replicas {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			errs[i] = seed(item)
		}(i, item)
	}

	wg.Wait()
	return errs
}
```

## Walkthrough

- The test's work function parks until the pool is saturated — `limit` goroutines inside — and records peak occupancy.
- With the permit released early, all 48 replica enter at once and the recorded peak is 48 against a limit of 4.
- The bounded 500ms window means a correct implementation always drains: each wave saturates, unblocks, and the next one enters.
- `budget_over_input` shows the peak is capped by the input size, not the configured limit.

## Pitfalls

- Releasing the permit immediately after acquiring it — the bug here, and it reads as symmetric, tidy code.
- Releasing without `defer`, so a panic or early return leaks a permit and the pool shrinks to nothing.
- Acquiring outside the goroutine, in the parent loop, which serialises the spawn instead of the work.
- Trusting a limit that is never measured; assert peak concurrency in a test.
