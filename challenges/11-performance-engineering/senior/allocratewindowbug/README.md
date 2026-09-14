# The Allocation Rate Climbs Forever On An Idle Process

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A service that has been idle for an hour reports a steadily rising allocation rate. Restarting it drops the rate to near zero, and then it starts climbing again. The graph tracks how long the process has been up, not what it is doing — a cumulative counter is being reported as though it were an interval measurement.

## Task

Fix the single planted bug in [allocratewindowbug.go](allocratewindowbug.go):

1. Find and fix the one bug so the rate is computed from the change in `TotalAlloc` between the two readings.
2. An idle window must rate as 0.
3. Windows of zero elapsed time must still be skipped, and the output length must not change otherwise.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Rates([{0 1000} {1000 3000}])
Output: [2000]
```

**Example 2:**

```
Input:  Rates([{0 5000} {1000 5000}])
Output: [0]
```

**Example 3:**

```
Input:  Rates([{0 0} {500 100} {1500 300}])
Output: [200 200]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Counter vs gauge** | `TotalAlloc` and `NumGC` are monotonic counters; a rate is the derivative, never the raw value. |
| 2 | **Rate = Δvalue / Δtime** | Both halves must be deltas over the same window. |
| 3 | **The idle test** | A quiet process must rate zero; if it does not, the numerator is cumulative. |

## Hint

Only one of the two readings is being used.

## Validate

```bash
make verify
```
