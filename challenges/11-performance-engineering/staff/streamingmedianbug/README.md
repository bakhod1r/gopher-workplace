# The Running Median Reports Zero For Odd-Length Streams

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The latency panel reads the running median off two heaps: the smaller half largest-first, the larger half smallest-first, with the middle sample sitting on top of the low heap. After a restart, the very first sample makes the panel show 0, and the two halves are inspected to find the low heap empty while the high heap holds the only sample. The rebalance step moves a sample across on every push, including the pushes that had already left the heaps balanced.

## Task

Fix the single planted bug in [streamingmedianbug.go](streamingmedianbug.go):

1. Find and fix the one bug so `low` holds exactly `ceil(n/2)` samples after every push.
2. `Push` must stay O(log n) and `Median` must stay O(1) and allocation-free.
3. Medians over even-length streams must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Push(4); Median()
Output: 4, true
```

**Example 2:**

```
Input:  Push(5); Push(15); Median()
Output: 10, true
```

**Example 3:**

```
Input:  Push(5); Push(15); Push(1); Halves()
Output: 2, 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Two-heap median** | The median is a heap top only while the split is exactly `ceil(n/2)` / `floor(n/2)`. |
| 2 | **Rebalance conditions** | A half is over-full when it exceeds the other by more than one, not when it merely exceeds it. |
| 3 | **O(1) queries** | Reading tops keeps the query free; recomputing the median per sample makes the stream quadratic. |

## Hint

By how much is `low` allowed to exceed `high` before it is actually unbalanced?

## Validate

```bash
make verify
```
