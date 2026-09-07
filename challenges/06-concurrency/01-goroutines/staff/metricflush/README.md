# Metric Flush

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The metrics exporter fans samples out to a pool of scrapers, funnels them back through one channel, and writes them to the sink in fixed-size batches. It takes a `batchSize` so its memory stays flat against a stream that never ends. Against the test fixture it is perfect. Against the live feed the exporter's RSS climbs all afternoon and the pod is OOM-killed at the daily traffic peak.

The code in [metricflush.go](metricflush.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ExportSamples` so that:

1. No batch handed to `flush` is larger than `batchSize` — the graded constraint, checked over 500,000 samples.
2. The number of flushes is `ceil(len(samples)/batchSize)`, and every sample reaches the sink exactly once.
3. The exporter's own memory is bounded by `batchSize`, not by the length of the stream.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ExportSamples(make([]float64, 10), 2, 4, flush) => 10  (3 batches: 4, 4, 2)
```

**Example 2:**

```
ExportSamples(nil, 4, 100, flush)               => 0
```

**Example 3:**

```
ExportSamples(samples, 4, 0, flush)             => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Streaming vs buffering** | A consumer that accumulates before acting has memory proportional to the input; one that acts per batch has memory proportional to the batch. |
| 2 | **Reusing the batch slice** | `pending = pending[:0]` keeps the capacity and resets the length, so the steady state allocates nothing per batch. |
| 3 | **The partial final batch** | Ranging over a closed channel ends with leftovers in hand; forgetting to flush them silently drops data. |
| 4 | **Correct is not bounded** | The buggy version reports the right total. Correctness tests alone will never find this defect. |

## Hint

Ask what the peak length of `pending` is as a function of the input, and what you want it to be.

## Validate

```bash
make verify
go test -race ./...
```
