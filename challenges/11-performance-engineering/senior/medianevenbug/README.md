# The Median Of An Even Sample Set Is Biased High

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A before/after comparison of two runs shows the median moving even though the distribution barely changed. Runs with an odd sample count agree with the reference tool; runs with an even count always come out slightly higher. With only two samples, the reported median is simply the larger one.

## Task

Fix the single planted bug in [medianevenbug.go](medianevenbug.go):

1. Find and fix the one bug so an even sample count returns the mean of the two middle samples.
2. An odd sample count must still return the middle sample.
3. The input slice must not be reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Median([1 2 3 4])
Output: 2.5
```

**Example 2:**

```
Input:  Median([5 1 3])
Output: 3
```

**Example 3:**

```
Input:  Median([10 20])
Output: 15
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Median is defined by parity** | Odd counts have a middle element; even counts do not, and need the mean of two. |
| 2 | **Integer division of the index** | `n/2` is the upper middle for even `n`, which biases the result upward. |
| 3 | **A statistic need not be an observed value** | Refusing to return a value between samples is what produces the bias. |

## Hint

Ask what `n/2` points at when `n` is 2, then when it is 3.

## Validate

```bash
make verify
```
