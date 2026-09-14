# The Throughput Graph Reads A Billion Times Too Low

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A service handling three hundred requests over two seconds shows up on the throughput panel as 0.00000015. The shape of the graph is right — peaks and troughs in the correct places — but every value is scaled by a constant factor of roughly a billion. That factor is the number of nanoseconds in a second.

## Task

Fix the single planted bug in [ratewindowdivbug.go](ratewindowdivbug.go):

1. Find and fix the one bug so the result is events per second.
2. Sub-second windows must scale up correctly, not down.
3. A window of zero or less must still return 0.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  PerSecond(300, 2s)
Output: 150
```

**Example 2:**

```
Input:  PerSecond(50, 500ms)
Output: 100
```

**Example 3:**

```
Input:  PerSecond(600, 1m)
Output: 10
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`time.Duration` is nanoseconds** | Converting it to `float64` gives a nanosecond count, not seconds. |
| 2 | **`d.Seconds()`** | The conversion that states its unit in its name is the one that stays correct. |
| 3 | **Constant-factor errors** | A graph with the right shape and the wrong magnitude is a unit bug, not a logic bug. |

## Hint

Ask what unit `float64(window)` is expressed in.

## Validate

```bash
make verify
```
