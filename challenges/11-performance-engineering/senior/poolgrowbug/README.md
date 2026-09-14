# One Huge Request Pins Memory Forever

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Resident memory steps up whenever an unusually large payload arrives, and never comes back down. The pool that was added to reduce allocation is holding the outlier buffers: a single 1 MiB request leaves a 1 MiB buffer in the pool, one per worker, for the life of the process. Ordinary traffic never releases them because the pool keeps handing them back out.

## Task

Fix the single planted bug in [poolgrowbug.go](poolgrowbug.go):

1. Find and fix the one bug so buffers grown beyond `MaxKeep` are dropped instead of recycled.
2. A buffer whose capacity is exactly `MaxKeep` must still be kept.
3. Ordinary buffers must still be recycled and counted.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Put(buffer of 100 bytes)
Output: Kept() == 1
```

**Example 2:**

```
Input:  Put(buffer grown to 1 MiB)
Output: Kept() == 0
```

**Example 3:**

```
Input:  Put(buffer with cap MaxKeep)
Output: Kept() == 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A pool retains what it is given** | `sync.Pool` frees entries only under GC pressure, and hands back whatever capacity was put in. |
| 2 | **Capacity, not length** | `len` is reset on `Get`; the memory that is pinned is `cap`. |
| 3 | **Bound what you recycle** | A cap on the recycled size turns an unbounded high-water mark into a bounded one. |

## Hint

Nothing in `Put` looks at how big the buffer became.

## Validate

```bash
make verify
```
