# The Smoothed Line Drifts Away From The Data

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A rolling average is meant to sit inside the range of the samples it covers. This one starts out right and then wanders upward as the series goes on, ending well above every sample in its own window. The running sum is growing when it should be staying level: something other than the sample that left the window is being subtracted.

## Task

Fix the single planted bug in [movingavgwindowbug.go](movingavgwindowbug.go):

1. Find and fix the one bug so each step removes the sample that just left the window.
2. The one-pass carried sum must stay — do not recompute each window from scratch.
3. Output length and the handling of oversized windows must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  MovingAvg([1 2 3 4], 2)
Output: [1.5 2.5 3.5]
```

**Example 2:**

```
Input:  MovingAvg([1 2 3 4 5], 3)
Output: [2 3 4]
```

**Example 3:**

```
Input:  MovingAvg([5 7], 1)
Output: [5 7]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sliding window invariant** | After adding `samples[i]`, the window is `[i-w+1, i]`, so the sample leaving is `samples[i-w]`. |
| 2 | **Carried state must stay exact** | An incremental sum that removes the wrong term never recovers; the error accumulates. |
| 3 | **Off-by-one under an inclusive/exclusive mix** | `i-w` and `i-w+1` differ only in whether the new element has been added yet. |

## Hint

At `i == w` the window has just become `[1, w]`. Which index is no longer in it?

## Validate

```bash
make verify
```
