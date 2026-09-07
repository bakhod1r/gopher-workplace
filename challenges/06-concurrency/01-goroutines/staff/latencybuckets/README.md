# Latency Buckets

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The latency histogram behind the SLO dashboard is built by binning half a million samples across a pool of workers. The p99 it reports drifts lower than the raw samples justify, the sample count never quite matches the request count, and the gap grows with the size of the worker pool.

The code in [latencybuckets.go](latencybuckets.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `BuildHistogram` so that:

1. Every sample lands in exactly one bucket, and the bucket totals are exact.
2. It holds for 500,000 samples over 16 buckets with 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race.
4. The shared histogram is touched once per worker, not once per sample.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
BuildHistogram([]int{0, 1, 1}, 2, 1) => [1 2]
```

**Example 2:**

```
BuildHistogram(nil, 4, 4)            => []
```

**Example 3:**

```
BuildHistogram(samples, 0, 4)        => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`h[i]++` on shared memory** | A load, an add and a store on an address several goroutines are using — the textbook lost update. |
| 2 | **Per-worker histograms** | Sixteen counters per worker is a few hundred bytes. Private state removes the race and the contention together. |
| 3 | **False sharing** | Adjacent `int64` counters live on one 64-byte cache line, so even *correct* atomic increments on neighbouring buckets bounce that line between cores. |
| 4 | **Merge once at the end** | The merge is `buckets` additions per worker, done after the parallel phase — invisible next to half a million samples. |

## Hint

The bug is not the modulo. Ask what two workers do when their samples fall in the same bucket.

## Validate

```bash
make verify
go test -race ./...
```
