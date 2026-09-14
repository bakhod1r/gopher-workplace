# Shard Metric Fan-In

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The metrics collector polls every storage shard on its own goroutine and merges the samples into one stream for the report writer. Shards produce wildly different numbers of samples: a hot shard emits hundreds, an idle one emits none.

The code in [metricfanin.go](metricfanin.go) compiles, and on a one-sample-per-shard test it looks perfect — but real shards lose samples. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `MergeShardStats` so that:

1. Every sample from every shard appears in the result exactly once.
2. The result is sorted, and an empty input returns an empty non-nil slice.
3. The producers are all allowed to finish — none is left blocked on a send.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
MergeShardStats({"a": [1 2 3]}, render) => ["a=1" "a=2" "a=3"]
```

**Example 2:**

```
MergeShardStats({"a": [1], "b": [2]}, render) => ["a=1" "b=2"]
```

**Example 3:**

```
MergeShardStats(nil, render) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fan-in termination** | The collector must run until the merged channel is *closed*, not until some guessed count is reached. |
| 2 | **The closer goroutine** | `wg.Wait(); close(merged)` is the only thing that knows when every producer is finished. |
| 3 | **Sources ≠ samples** | One producer emits many values; counting producers and counting values are unrelated numbers. |
| 4 | **Silent truncation** | A short read leaves producers blocked and the report merely *smaller* — no error, no panic. |

## Hint

Count what the closer goroutine is already telling you, instead of guessing a number from the input.

## Validate

```bash
make verify
go test -race ./...
```
