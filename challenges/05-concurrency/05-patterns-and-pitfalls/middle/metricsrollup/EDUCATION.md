# Metrics Scrape Rollup

## Intuition

Earlier fan-out puzzles avoided locks by giving each goroutine its own index. That trick needs the destination to be known before the work runs. Here it is not: which rollup a line belongs to is the *output* of parsing. So the pool computes in parallel and then serialises for a few nanoseconds on a shared map — the classic map-reduce shape, with the reduce protected by a mutex.

## Approach

1. Guard the finished context and the empty input; floor `workers` at 1.
2. Derive a cancellable context, `defer cancel()`.
3. Feeder goroutine sends every line on `jobs` (cancel-aware) and closes it.
4. Pool: `workers` goroutines ranging `jobs`. Call `parse` *outside* the lock; on error record `firstErr` once and `cancel()`; on success take the mutex and fold the sample into `totals`.
5. `wg.Wait()`, return the error if any, otherwise turn the map into a slice and `sort.Slice` it by metric name.

## Solution

```go
func RollupSamples(ctx context.Context, lines []string, workers int, parse func(context.Context, string) (Sample, error)) ([]Rollup, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, nil
	}
	if workers < 1 {
		workers = 1
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, line := range lines {
			select {
			case jobs <- line:
			case <-runCtx.Done():
				return
			}
		}
	}()

	var mu sync.Mutex
	totals := make(map[string]Rollup)
	var firstErr error

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for line := range jobs {
				if runCtx.Err() != nil {
					continue
				}
				s, err := parse(runCtx, line)

				mu.Lock()
				if err != nil {
					if firstErr == nil {
						firstErr = err
						cancel()
					}
					mu.Unlock()
					continue
				}
				r := totals[s.Metric]
				r.Metric = s.Metric
				r.Count++
				r.Sum += s.Value
				totals[s.Metric] = r
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	out := make([]Rollup, 0, len(totals))
	for _, r := range totals {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Metric < out[j].Metric })
	return out, nil
}
```

## Walkthrough

Five thousand lines across twenty metric names go through eight parsers. Each parser does its string work with no lock held, then holds the mutex just long enough to read a `Rollup` value out of the map, bump two fields, and write it back. Because `Rollup` is a value type, that read-modify-write is three separate operations on the map — splitting them across the lock boundary would lose updates, and the test's exact `Count == Sum == 250` assertion is designed to catch precisely that.

The map is turned into a slice only after `wg.Wait()`, on the single remaining goroutine, so the sort needs no synchronisation at all.

## Pitfalls

- `totals[s.Metric] = r` outside the lock: the runtime detects the concurrent map write and kills the process with "fatal error: concurrent map writes" — which no `recover` can catch.
- Holding the mutex across `parse`: every worker queues behind the lock and the pool becomes a single thread with extra steps.
- Ranging the map without sorting: the rollup order changes between runs.
- Using `sync.Map` because "it's the concurrent one": it does not make `Count++` atomic, so the lost-update bug survives.
