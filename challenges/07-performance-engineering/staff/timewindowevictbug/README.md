# The Sliding Window That Never Slides

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The rate limiter's sliding window is supposed to hold a fixed horizon of samples, so its memory depends on the arrival rate and not on how long the process has been up. The instance that has been running longest is now the one using the most memory, its window mean reflects traffic from hours ago, and restarting it resets both.

## Task

Fix the single planted bug in [timewindowevictbug.go](timewindowevictbug.go):

1. Evict the samples that have actually fallen outside the horizon.
2. A sample exactly one horizon old is still inside the window and must be kept.
3. Over a hundred thousand advancing timestamps the retained count must stay bounded by the horizon, and the retained samples must be the newest ones.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewWindow(10); Add(1, 1); Add(20, 2); Len()
Output: 1
```

**Example 2:**

```
Input:  NewWindow(10); Add(0, 1); Add(10, 2); Len()
Output: 2
```

**Example 3:**

```
Input:  NewWindow(100), timestamps 0..99999 one per millisecond; Len()
Output: 101
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Which end is which** | A queue evicts from the front; the eviction test has to read the front too. |
| 2 | **Bounded state** | "Sliding" is a memory guarantee, and a guarantee you do not assert is a leak waiting to happen. |
| 3 | **Inclusive horizons** | Deciding whether the boundary sample is in or out is part of the specification, not an accident of the comparison. |

## Hint

The loop pops from one end of the slice and tests the other.

## Validate

```bash
make verify
```
