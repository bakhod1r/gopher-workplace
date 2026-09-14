# The Latency Window Reports Old Samples As New

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A rolling window of the last three latencies is fed 1, 2, 3, 4. It reports 4, 2, 3 — the newest sample first, followed by two older ones, in an order no reader expects. Until the buffer wraps for the first time, everything looks perfect, so this only shows up once the process has been running longer than the window.

## Task

Fix the single planted bug in [ringoverwritebug.go](ringoverwritebug.go):

1. Find and fix the one bug so `Snapshot` returns the retained samples oldest first.
2. A buffer that has not wrapped yet must still read from index 0.
3. The snapshot must remain a copy, unaffected by later `Add` calls.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewRing(3); Add 1,2,3,4; Snapshot
Output: [2 3 4]
```

**Example 2:**

```
Input:  NewRing(3); Add 1,2; Snapshot
Output: [1 2]
```

**Example 3:**

```
Input:  NewRing(2); Add 1..7; Snapshot
Output: [6 7]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Where the oldest sample lives** | Once full, the write cursor points at the oldest entry, not the newest. |
| 2 | **The unfilled case** | Before wrapping, `pos == count`, so reading from index 0 is already correct. |
| 3 | **Modular indexing** | `(start+i) % len` walks the ring; only `start` decides the phase. |

## Hint

`r.pos` is where the next write goes. What is currently stored there?

## Validate

```bash
make verify
```
