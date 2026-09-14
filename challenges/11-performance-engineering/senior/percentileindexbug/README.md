# A p50 That Is Really A p75

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The latency panel has looked slightly pessimistic for months: p50 sits where p75 should be, and p100 is fine. The rank arithmetic is right; the code then uses that rank as an index without accounting for the fact that ranks count from one and indexes count from zero.

## Task

Fix the single planted bug in [percentileindexbug.go](percentileindexbug.go):

1. Find and fix the one bug so `Percentile` returns the sample at rank `ceil(p/100 * n)`.
2. p0 must give the smallest sample and p100 the largest.
3. The clamping, sorting-a-copy and empty-input behaviour must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Percentile([1 2 3 4], 50)
Output: 2
```

**Example 2:**

```
Input:  Percentile([1..100], 99)
Output: 99
```

**Example 3:**

```
Input:  Percentile([1 2 3 4], 0)
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Rank is 1-based, indexes are 0-based** | The conversion is one subtraction and it is easy to skip. |
| 2 | **The clamp hides the top end** | p100 still lands on the last element, so the bug is invisible where people check first. |
| 3 | **Consistently pessimistic is a tell** | A percentile shifted by one rank looks like a small real regression. |

## Hint

`ceil(0.5 * 4)` is 2. Which element of a zero-based slice is rank 2?

## Validate

```bash
make verify
```
