# The Aggregator That Allocates Per Call

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The metrics ingest path folds samples into a fixed set of buckets millions of times a minute. The aggregator was written to own one scratch slice so the hot loop costs nothing but the addition; its documented contract even warns callers that the returned totals are a view valid only until the next call. The heap profile disagrees: the bucket slice is the largest single allocation site in the service.

## Task

Fix the single planted bug in [allocceilingbug.go](allocceilingbug.go):

1. Make `Aggregate` fold into the aggregator's own scratch buffer instead of a new one.
2. Each call must still start from zeroed buckets, so a batch never inherits the previous batch's totals.
3. `testing.AllocsPerRun` over `Aggregate` must report 0, at small and large input sizes alike.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewAggregator(2).Aggregate([]Sample{{0, 5}, {1, 7}, {2, 3}})
Output: [8 7]
```

**Example 2:**

```
Input:  a.Aggregate([{0,100},{1,100}]) then a.Aggregate([{0,1}])
Output: [1 0]   (the second call starts from zero)
```

**Example 3:**

```
Input:  AllocsPerRun over a.Aggregate(1024 samples) on a warm aggregator
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reusing a scratch buffer** | An owned buffer only helps if the hot path actually uses it. |
| 2 | **`clear` on a slice** | Zeroing in place is how you reuse storage without reallocating it. |
| 3 | **`testing.AllocsPerRun`** | An allocation ceiling is an assertion, not a hope; warm up first, then measure. |

## Hint

The aggregator has a field that no line of `Aggregate` currently reads.

## Validate

```bash
make verify
```
