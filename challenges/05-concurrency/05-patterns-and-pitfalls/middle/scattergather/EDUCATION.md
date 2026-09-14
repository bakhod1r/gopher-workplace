# Federated Search Scatter-Gather

## Intuition

Scatter-gather is fan-out with a merge instead of a reduce. The gather step is where people reach for a mutex-protected shared slice — and they do not need one. Give each shard its own slot in a pre-sized slice of slices, and the concurrent phase writes to disjoint memory; the merge happens afterwards, on one goroutine, where ordinary sequential code applies.

## Approach

1. Guard the finished context; return an empty slice when there are no shards.
2. Derive a cancellable context, `defer cancel()`.
3. `perShard := make([][]string, len(shards))`; one goroutine per shard writing `perShard[i]`.
4. On error, record `firstErr` under a mutex and `cancel()`.
5. `wg.Wait()`; return the error if any; otherwise flatten `perShard`, sort, and return.

## Solution

```go
func SearchIndex(ctx context.Context, query string, shards []string, search func(context.Context, string, string) ([]string, error)) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(shards) == 0 {
		return []string{}, nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	perShard := make([][]string, len(shards))

	var mu sync.Mutex
	var firstErr error

	var wg sync.WaitGroup
	for i, shard := range shards {
		wg.Add(1)
		go func(i int, shard string) {
			defer wg.Done()
			if runCtx.Err() != nil {
				return
			}
			hits, err := search(runCtx, shard, query)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				mu.Unlock()
				return
			}
			perShard[i] = hits
		}(i, shard)
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	merged := []string{}
	for _, hits := range perShard {
		merged = append(merged, hits...)
	}
	sort.Strings(merged)
	return merged, nil
}
```

## Walkthrough

Sixty-four shards produce sixty-four goroutines that each fill their own slot. The gather loop runs after `wg.Wait()`, so it sees every write — the wait is the memory barrier that makes those writes visible — and it can use plain `append` because it is the only goroutine left.

A `nil` slot from an empty shard flattens to nothing, which is why `empty-a` contributes no hits rather than a nil entry in the output. And because the merged slice starts as `[]string{}` rather than `var merged []string`, the "every shard empty" case returns a non-nil empty result, matching the no-shards case.

## Pitfalls

- Appending straight into a shared `merged` slice from the shard goroutines: a data race, and a different result order on every run.
- Returning the partial merge alongside the error: the caller cannot distinguish "no hits" from "one shard was down".
- Skipping the sort because each shard already returns sorted hits: the *concatenation* of sorted lists is not sorted.
- Forgetting the `runCtx.Err()` pre-check: shards keep issuing queries against an index that is already known to be failing.
