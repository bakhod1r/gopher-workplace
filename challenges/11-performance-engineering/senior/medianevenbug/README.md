# A Median That Leans High

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The median of an even-sized sample set always comes back as the upper of the two middle values. On large datasets it is invisible; on the ten-sample benchmark summaries the team actually reads, it is a consistent upward bias — and reversing the input does not change it, which is the wrong kind of stability.

## Task

Fix the single planted bug in [medianevenbug.go](medianevenbug.go):

1. Find and fix the one bug so an even-sized sample set returns the mean of the two middle values.
2. The odd-sized case must keep returning the middle sample.
3. The input must not be modified, and `MedianAbsoluteDeviation` must follow.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Median([1 2 3 4])
Output: 2.5
```

**Example 2:**

```
Input:  Median([10 20])
Output: 15
```

**Example 3:**

```
Input:  Median([-10 -1 1 10])
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Even counts have two middles** | The median is their mean, which may be a value that never occurred. |
| 2 | **`len(s)/2` is the upper middle** | The lower one is at `len(s)/2 - 1`. |
| 3 | **Symmetry is the check** | A symmetric distribution must produce a median at its centre. |

## Hint

For an even count, one of the two middle samples is missing from the calculation.

## Validate

```bash
make verify
```
