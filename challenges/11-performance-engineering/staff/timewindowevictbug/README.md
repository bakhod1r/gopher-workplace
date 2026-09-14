# The One-Second Rate Window Is Always Empty

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The rate limiter counts requests over the last second. It reports zero under a load that is obviously not zero, and the oldest sample it holds is always older than the window rather than inside it. Eviction is running on the wrong side of the comparison: the fresh samples are the ones being dropped.

## Task

Fix the single planted bug in [timewindowevictbug.go](timewindowevictbug.go):

1. Find and fix the one bug so a sample is expired exactly when `now - ts >= width`.
2. Samples inside the window must be kept, in arrival order.
3. The window must stay bounded over an unbounded stream — memory is a function of the width, not of the stream length.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(1000); Add({0,5}); Add({1000,9}); Len(), Sum(), Oldest()
Output: 1, 9, 1000
```

**Example 2:**

```
Input:  New(1000); Add at ts 0, 500, 900; Len(), Oldest()
Output: 3, 0
```

**Example 3:**

```
Input:  New(1000); 200000 samples one millisecond apart; Len()
Output: at most 1000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Window boundaries** | `now - ts < width` is inside; the same expression is not the eviction predicate. |
| 2 | **Half-open intervals** | A sample exactly one width old is out — pick the boundary once and hold it everywhere. |
| 3 | **Bounded memory over an unbounded stream** | Eviction is what makes the window's cost depend on the width instead of the stream. |

## Hint

Read the name of the function against what its expression is true for.

## Validate

```bash
make verify
```
