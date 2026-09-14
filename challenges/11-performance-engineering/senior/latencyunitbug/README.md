# Every Fast Request Is Recorded As Zero Milliseconds

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The latency histogram has a suspiciously tall bar at exactly 0ms and none at all between 0 and 1. Every request faster than a millisecond is being filed as instantaneous, and a 1.5ms request lands in the same bucket as a 1.0ms one. The p50 that comes out of this histogram is meaningless below the millisecond.

## Task

Fix the single planted bug in [latencyunitbug.go](latencyunitbug.go):

1. Find and fix the one bug so fractional milliseconds are preserved.
2. Whole-millisecond durations must convert exactly as before.
3. A nil input still returns an empty, non-nil slice.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Millis([1500µs])
Output: [1.5]
```

**Example 2:**

```
Input:  Millis([250µs])
Output: [0.25]
```

**Example 3:**

```
Input:  Millis([1s])
Output: [1000]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`time.Duration` is an integer** | Dividing two durations is integer division, and it truncates. |
| 2 | **Convert last** | Widen to `float64` before dividing, never after. |
| 3 | **`d.Seconds()`** | The standard library already returns a `float64`; scaling it is exact enough and states the unit. |

## Hint

Both operands of the division are integers, so the result is too.

## Validate

```bash
make verify
```
