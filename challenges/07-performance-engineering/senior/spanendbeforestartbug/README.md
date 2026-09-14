# The Span That Ends Before It Starts

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The trace summary shows a handful of requests with negative total time, and many more whose totals are simply too low. A few spans in every trace have an end timestamp earlier than their start — a dropped end event, a clock adjustment between threads — and each one is being *subtracted* from the total instead of ignored.

## Task

Fix the single planted bug in [spanendbeforestartbug.go](spanendbeforestartbug.go):

1. Find and fix the one bug so malformed spans contribute nothing to the total.
2. Zero-length spans are well formed and must still be counted (as zero).
3. `TotalNS` must never return a negative value.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TotalNS([{a,0,10}, {b,30,20}])
Output: 10
```

**Example 2:**

```
Input:  TotalNS([{a,100,0}, {b,200,100}])
Output: 0
```

**Example 3:**

```
Input:  TotalNS([{a,5,5}])
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Trace timestamps come from many clocks** | Skew and dropped events are normal, so parsers must be defensive. |
| 2 | **Skipping is not subtracting** | A negative duration silently cancels real time from other spans. |
| 3 | **The malformed count is data** | `DroppedCount` tells you whether to trust the total at all. |

## Hint

There is already a predicate that says whether a span is usable.

## Validate

```bash
make verify
```
