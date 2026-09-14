# Ninety Seconds Of Pause Per Minute

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The GC dashboard reports a pause share above 100% during heavy churn, which is not a thing that can happen. Pause intervals arriving from more than one source overlap and nest, and the summariser adds each one's full duration to the total — so overlapping wall-clock time is counted as many times as it was reported.

## Task

Fix the single planted bug in [gcpauseoverlapbug.go](gcpauseoverlapbug.go):

1. Find and fix the one bug so overlapping intervals contribute their union, not their sum.
2. A pause fully nested inside another must add nothing.
3. Disjoint pauses must still add up, and unsorted input must still work.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TotalNS([{0,10}, {5,20}])
Output: 20
```

**Example 2:**

```
Input:  TotalNS([{0,100}, {10,20}])
Output: 100
```

**Example 3:**

```
Input:  TotalNS([{0,50}, {10,60}, {20,70}, {30,80}])
Output: 80
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Interval union, not interval sum** | Sort by start, sweep with a cursor at the furthest end seen so far. |
| 2 | **The cursor is the clamp** | A new interval only contributes from `max(start, cursor)` onward. |
| 3 | **Percentages are the sanity check** | Any share above 100% of the window means intervals were double counted. |

## Hint

`cursor` already holds the end of everything counted so far. The start is not using it.

## Validate

```bash
make verify
```
