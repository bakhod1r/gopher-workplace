# The Pool That Keeps Every Size It Has Ever Seen

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The response encoder borrows byte buffers from a small pool. Almost every response is a few hundred bytes, but a handful of endpoints occasionally build a multi-megabyte export. The pool was given a maximum buffer size and a maximum item count precisely so those exports could not stay resident — yet the process's steady-state footprint climbs for hours after an export run and never comes back down.

## Task

Fix the single planted bug in [poolcapleakbug.go](poolcapleakbug.go):

1. Find and fix the one bug so `Put` honours both of the pool's limits.
2. A buffer with capacity above `MaxCap`, or one arriving when the pool already holds `MaxItems`, must be dropped and counted in `Dropped`.
3. Retained capacity must stay bounded no matter how long a mixed-size workload runs.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  p := NewPool(1024, 4); p.Put(make([]byte, 0, 64)); p.Retained()
Output: 64
```

**Example 2:**

```
Input:  p := NewPool(1024, 4); p.Put(make([]byte, 0, 1<<20)); p.Retained(), p.Dropped()
Output: 0, 1
```

**Example 3:**

```
Input:  p := NewPool(1024, 1); two 8-byte buffers put back; p.Len(), p.Kept()
Output: 1, 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A pool is a cache with a budget** | Without an admission rule it is just a list that only ever grows. |
| 2 | **`cap`, not `len`** | A buffer returned with length 0 still pins its full backing array. |
| 3 | **Dropping is the cheap path** | Refusing a buffer costs nothing; the GC reclaims it, and the next `Get` allocates a right-sized one. |
| 4 | **Bounded retention as the test** | The dial is 100000 mixed-size cycles: retained bytes must stay under `MaxCap * MaxItems`. |

## Hint

`maxCap` and `maxItems` are stored on the pool and read by nothing that decides what to keep.

## Validate

```bash
make verify
```
