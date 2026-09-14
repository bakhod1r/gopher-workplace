# The Mean Of The Means

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The overall latency panel reads 50ms. Every endpoint reads 1ms except a health check that is called once an hour and takes 100ms. The rollup is averaging the endpoints instead of the requests, so a single hourly call carries the same weight as a million real ones.

## Task

Fix the single planted bug in [avgofavgbug.go](avgofavgbug.go):

1. Find and fix the one bug so each group's mean is weighted by its request count.
2. Equal counts must still give the plain mean of the group means.
3. Groups with no requests must contribute nothing, and no requests at all gives `0`.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Overall([{slow 100 1} {fast 1 999}])
Output: 1.099
```

**Example 2:**

```
Input:  Overall([{a 10 5} {b 20 5}])
Output: 15
```

**Example 3:**

```
Input:  Overall([{a 5 0}])
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Weight by the population** | Combining means requires the counts they were computed over. |
| 2 | **Equal counts hide it** | The two formulas agree exactly when every group is the same size. |
| 3 | **The rollup is the number people see** | It ends up on the dashboard that drives decisions. |

## Hint

Both accumulators ignore the group's count.

## Validate

```bash
make verify
```
