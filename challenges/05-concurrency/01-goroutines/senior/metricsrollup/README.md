# Metrics Rollup

**Level:** senior
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The metrics flusher rolls a window of samples into one counter before shipping it upstream. A rollup that under-counts silently deflates every dashboard built on it.

The code in [metricsrollup.go](metricsrollup.go) compiles, reads plausibly, and is wrong: the total is short, and short by a different amount each run. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RollupMetrics` so that:

1. The returned total must equal the sum of the work function over every sample.
2. The accumulation happens under a lock (or an atomic), never as a bare `+=` from many goroutines.
3. The fan-out stays concurrent; the lock covers only the accumulate step.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RollupMetrics([]int{1, 2, 3}, identity) => 6
```

**Example 2:**

```
RollupMetrics([]int{5}, identity)       => 5
```

**Example 3:**

```
RollupMetrics(nil, identity)            => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Read-modify-write** | `total += x` is a load, an add and a store. Two goroutines interleaving them lose one of the two updates. |
| 2 | **`sync.Mutex`** | The smallest critical section that still makes the update atomic: lock, add, unlock. |
| 3 | **Lock granularity** | Do the expensive work outside the lock and hold it only for the accumulate. |
| 4 | **Data race** | The detector flags the unsynchronised `+=` even on runs where the arithmetic happens to come out right. |

## Hint

Write out the three machine steps behind `+=` and interleave two goroutines by hand.

## Validate

```bash
make verify
go test -race ./...
```
