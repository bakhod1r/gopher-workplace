# One Tiny Batch Dominates The Average

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A benchmark runs a one-operation warm-up batch and then a batch of ninety-nine. The warm-up operation takes 100ns, the rest take 1ns each. The reported mean is about 50ns per operation — as if half of all work were slow. The batch that ran a single operation is carrying the same weight as the batch that ran ninety-nine.

## Task

Fix the single planted bug in [avgofavgbug.go](avgofavgbug.go):

1. Find and fix the one bug so the mean is total time over total operations.
2. Batches that ran no operations must contribute nothing, and no operations at all must return 0.
3. Do not change the function signature.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  AvgNsPerOp([{1 100} {99 99}])
Output: 1.99
```

**Example 2:**

```
Input:  AvgNsPerOp([{10 100} {10 200}])
Output: 15
```

**Example 3:**

```
Input:  AvgNsPerOp([{0 500} {2 10}])
Output: 5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The average of averages is not the average** | It is only equal when every group has the same size. |
| 2 | **Weighted mean** | Accumulate the numerator and the denominator separately, divide once at the end. |
| 3 | **Where the bias points** | Small batches are noisy; giving them equal weight amplifies exactly the least reliable data. |

## Hint

Two accumulators are needed, and only one of them is currently counting the right thing.

## Validate

```bash
make verify
```
