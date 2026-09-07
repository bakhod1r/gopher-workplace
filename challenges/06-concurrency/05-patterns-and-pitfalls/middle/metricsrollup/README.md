# Metrics Scrape Rollup

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

The metrics collector scrapes raw exposition lines from hundreds of targets and folds them into per-metric aggregates before writing to the time-series database. Parsing is the expensive part, so it runs on a pool — but the destination of a sample is only known *after* parsing, so the workers cannot write into pre-assigned slots. They share one map, and that map needs a lock.

## Task

Implement the stubbed function in [metricsrollup.go](metricsrollup.go) so that:

1. Parse the lines on a pool of `workers` goroutines (a count below 1 means 1).
2. Fold every sample into a `map[string]Rollup`, guarded by a mutex, counting samples and summing values.
3. Return the rollups sorted by metric name.
4. On the first parse error, cancel the pool and return that error with a nil slice.
5. Return `ctx.Err()` with a nil slice for an already-finished context, and `nil, nil` when nothing was scraped.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  RollupSamples(live ctx, ["cpu:2" "cpu:3"], 2, parse)
Output: [{cpu 2 5}], nil
```

**Example 2:**

```
Input:  RollupSamples(live ctx, ["cpu:1" "bad-line"], 2, parse)
Output: nil, errParse
```

**Example 3:**

```
Input:  RollupSamples(cancelled ctx, ["cpu:1"], 2, parse)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Shared map reduce | When the key is computed by the worker, disjoint slots are impossible and a lock is the answer. |
| 2 | Concurrent map access | Two goroutines writing one map is not merely a race — the Go runtime aborts the process. |
| 3 | Read-modify-write | `r := m[k]; r.Sum += v; m[k] = r` must happen inside one critical section. |
| 4 | Sorting the map | Map iteration order is randomised, so the rollups must be sorted before they are returned. |

## Hint

Parse outside the lock, aggregate inside it. The critical section should be three lines long.

## Validate

```bash
make verify
```
