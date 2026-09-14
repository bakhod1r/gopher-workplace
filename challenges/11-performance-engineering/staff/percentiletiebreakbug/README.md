# The Percentile That Lands One Rank Late

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Latency percentiles come from a nearest-rank calculation over the retained sample window. On synthetic data with a hundred distinct values nobody noticed anything, but production latencies are coarse — thousands of requests share the same rounded millisecond — and the reported p50 and p99 sit consistently one bucket above what the raw samples say. The alert thresholds were then retuned around the wrong numbers.

## Task

Fix the single planted bug in [percentiletiebreakbug.go](percentiletiebreakbug.go):

1. Find and fix the one bug so `Percentile` returns the element at nearest rank `ceil(p/100 * n)`, counting from 1.
2. `Percentile(vs, 100)` must stay the maximum, and an empty input must still report 0.
3. `Percentile` must agree with `RankOf` for every percentile from 1 to 100.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Percentile([]int{1, 2, 3, 4}, 50)
Output: 2
```

**Example 2:**

```
Input:  Percentile([]int{1, 2, 3, 4}, 25), Percentile([]int{1, 2, 3, 4}, 100)
Output: 1, 4
```

**Example 3:**

```
Input:  100000 samples, value i/1000, p50 and p99
Output: 49 and 98
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Nearest rank** | The rank is `ceil(p/100 * n)`, one-based; the slice index is one less. |
| 2 | **Integer ceiling** | `(p*n + 99) / 100` is the ceiling of `p*n/100` in integer arithmetic; plain division truncates. |
| 3 | **Clamping hides the edge case** | p100 is clamped back into range either way, which is why the maximum always looked right. |
| 4 | **Duplicates are the test** | With distinct values an off-by-one moves the answer slightly; with 1000 duplicates of each value it moves the answer into the next bucket, every time. |

## Hint

`RankOf` in the same file already states the rule the index is supposed to implement — compare the two expressions.

## Validate

```bash
make verify
```
