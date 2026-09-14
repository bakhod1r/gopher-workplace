# A Throughput Graph Pinned At Zero

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The requests-per-second panel reads 0.000001 for a service doing a thousand requests a second. The count is right and the window is right; the division is being done in nanoseconds and the label says seconds.

## Task

Fix the single planted bug in [ratewindowdivbug.go](ratewindowdivbug.go):

1. Find and fix the one bug so the rate is events per *second*.
2. Halving the window must double the reported rate.
3. The non-positive window guard and `CountIn` must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  three events in the first second; RatePerSec(_, 0, 1s)
Output: 3
```

**Example 2:**

```
Input:  the same events over half a second
Output: 6
```

**Example 3:**

```
Input:  1000 events one millisecond apart; RatePerSec(_, 0, 1s)
Output: 1000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Units in the denominator** | Dividing by nanoseconds gives events per nanosecond, off by a factor of 1e9. |
| 2 | **The shape still looks right** | The graph rises and falls correctly; only the axis is nonsense. |
| 3 | **Convert once, at the boundary** | Keep time in one unit internally and convert where it is reported. |

## Hint

`widthNS` is in nanoseconds. The result is meant to be per second.

## Validate

```bash
make verify
```
