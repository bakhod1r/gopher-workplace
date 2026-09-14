# Total GC Pause Exceeds The Wall Clock

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A one-second trace reports 1.4 seconds of stop-the-world pause. Every worker thread records its own view of each pause, so a single 10µs stop appears several times in the trace with overlapping intervals. Adding those up counts the same wall-clock microsecond once per thread.

## Task

Fix the single planted bug in [gcpauseoverlapbug.go](gcpauseoverlapbug.go):

1. Find and fix the one bug so overlapping spans contribute their union, not the sum of their lengths.
2. Disjoint spans must still add up, and a span fully inside another must add nothing.
3. Empty or inverted spans stay ignored, and the input must not be reordered.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  PausedMicros([{0 10} {5 15}])
Output: 15
```

**Example 2:**

```
Input:  PausedMicros([{0 100} {10 20}])
Output: 100
```

**Example 3:**

```
Input:  PausedMicros([{0 10} {20 25}])
Output: 15
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Union of intervals** | Sort by start, then sweep, extending the current run while the next span starts before it ends. |
| 2 | **Sum ≠ union** | They agree only when nothing overlaps, which is the case every naive test happens to use. |
| 3 | **Containment is the trap** | The straightforward sweep must take `max(end, s.End)`, or a contained span truncates the run. |

## Hint

The spans are already sorted by start. Carry the end of the run you are in.

## Validate

```bash
make verify
```
