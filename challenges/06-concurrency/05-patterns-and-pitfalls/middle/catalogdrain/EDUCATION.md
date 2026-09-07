# Catalog Reindex Graceful Drain

## Intuition

"Stop now" and "stop taking new work" are different orders. A graceful drain implements the second: the shutdown signal is wired only into the *feeder*, and the workers keep their normal `for sku := range jobs` loop. Closing the jobs channel is the sole thing that ends them, so nothing in flight is ever dropped.

## Approach

1. Return an empty report for an empty catalog; floor `workers` at 1.
2. Feeder goroutine: for each SKU, first do a non-blocking `select` on `shutdown` with a `default`. If it fires, append to `skipped` and continue. Otherwise `select` between sending on `jobs` and `shutdown`. `defer close(jobs)`.
3. Worker goroutines: `for sku := range jobs`, call `reindex`, and append the result to `reindexed` under a mutex.
4. Wait for the feeder and all workers, then sort both slices.

## Solution

```go
func DrainCatalog(shutdown <-chan struct{}, skus []string, workers int, reindex func(string) string) DrainReport {
	reindexed := []string{}
	skipped := []string{}
	if len(skus) == 0 {
		return DrainReport{Reindexed: reindexed, Skipped: skipped}
	}
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan string)

	var feeder sync.WaitGroup
	feeder.Add(1)
	go func() {
		defer feeder.Done()
		defer close(jobs)
		for _, sku := range skus {
			select {
			case <-shutdown:
				skipped = append(skipped, sku)
				continue
			default:
			}
			select {
			case jobs <- sku:
			case <-shutdown:
				skipped = append(skipped, sku)
			}
		}
	}()

	var mu sync.Mutex
	var pool sync.WaitGroup
	for w := 0; w < workers; w++ {
		pool.Add(1)
		go func() {
			defer pool.Done()
			for sku := range jobs {
				out := reindex(sku)
				mu.Lock()
				reindexed = append(reindexed, out)
				mu.Unlock()
			}
		}()
	}

	feeder.Wait()
	pool.Wait()

	sort.Strings(reindexed)
	sort.Strings(skipped)
	return DrainReport{Reindexed: reindexed, Skipped: skipped}
}
```

## Walkthrough

With `shutdown` already closed, the feeder's non-blocking pre-check fires on the very first SKU, so nothing is ever sent on `jobs`; every SKU lands in `Skipped` and the workers exit immediately on the closed channel. That determinism is entirely due to the `default` arm: without it, the second `select` would have two ready cases and Go would pick one at random, so a closed shutdown could still leak a SKU into the pool.

When the signal fires mid-run, the SKUs already handed out are still processed to completion — that is why the invariant test can assert `Reindexed` is non-empty *and* that the two slices together cover every SKU exactly once.

## Pitfalls

- Checking `shutdown` inside the worker loop: in-flight SKUs are abandoned and disappear from both slices.
- Closing `jobs` from the caller instead of the feeder: the feeder then sends on a closed channel and panics.
- Reading the report after only `pool.Wait()`: the feeder may still be appending to `skipped`, which the race detector flags.
- Appending to `reindexed` from several workers without the mutex: a classic slice-append data race.
