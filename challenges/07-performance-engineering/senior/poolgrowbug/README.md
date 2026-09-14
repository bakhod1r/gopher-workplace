# The Pool That Only Grows

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Steady-state traffic renders 32-byte payloads. Once an hour a bulk export renders a megabyte through the same pool, and the process RSS steps up and never comes back down. The pool is not leaking objects — it holds exactly one buffer — it is holding the *wrong* one forever.

## Task

Fix the single planted bug in [poolgrowbug.go](poolgrowbug.go):

1. Find and fix the one bug so buffers with capacity above `MaxRetainedCap` are dropped rather than retained.
2. A buffer whose capacity is exactly `MaxRetainedCap` must still be kept.
3. Retained buffers must still come back with length zero.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Put(make([]byte, 0, 64)); Len()
Output: 1
```

**Example 2:**

```
Input:  Put(make([]byte, 0, MaxRetainedCap+1)); Len()
Output: 0
```

**Example 3:**

```
Input:  100 x Handle(p, 32), then Handle(p, 1<<20), then 100 x Handle(p, 32); RetainedBytes()
Output: a few kilobytes, not a megabyte
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pools pin the high-water mark** | Without a cap check the pool converges on the largest buffer ever seen. |
| 2 | **`cap`, not `len`, is the memory cost** | A zero-length buffer can still be pinning a megabyte. |
| 3 | **Dropping is cheap** | Refusing an oversized buffer costs one allocation next time and bounds the steady state. |

## Hint

`Put` accepts every buffer offered to it, no matter how large it grew.

## Validate

```bash
make verify
```
