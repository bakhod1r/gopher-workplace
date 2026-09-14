# The p50 Is One Sample Too High

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The latency dashboard's p50 sits one bucket above what the raw samples say, and p90 reports the 10th of ten samples — the maximum — rather than the 9th. Every percentile is shifted by one rank in the same direction, which is the signature of an index computed for a 1-based rank and used on a 0-based slice.

## Task

Fix the single planted bug in [percentileindexbug.go](percentileindexbug.go):

1. Find and fix the one bug so `Percentile` uses the nearest-rank method: the smallest sample at or above p percent of the ordered data.
2. `p == 0` must return the minimum and `p == 100` the maximum.
3. The input slice must not be reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Percentile([1 2 3 4], 50)
Output: 2
```

**Example 2:**

```
Input:  Percentile([1 2 3 4 5 6 7 8 9 10], 90)
Output: 9
```

**Example 3:**

```
Input:  Percentile([5 1 9], 0)
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Nearest rank** | Rank is `ceil(p/100 · n)`, 1-based; the slice index is that minus one. |
| 2 | **Floor vs ceiling** | `int(x)` truncates toward zero — it is a floor, not the rounding a rank needs. |
| 3 | **Clamps hide the symptom** | The bounds check quietly turns the off-by-one into "always the max" at p100. |

## Hint

Count how many samples the returned index leaves below it, then compare with what p demands.

## Validate

```bash
make verify
```
