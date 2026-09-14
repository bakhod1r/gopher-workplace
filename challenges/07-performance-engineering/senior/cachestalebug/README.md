# The Bounded Cache That Is Not

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The symbol cache is bounded — the eviction list never exceeds the limit, the metric that reports its size looks flat, and the heap profile shows it holding every symbol the process has ever resolved. Two structures track the same set, and only one of them is being evicted from.

## Task

Fix the single planted bug in [cachestalebug.go](cachestalebug.go):

1. Find and fix the one bug so an evicted key is a miss on `Get` and `Len` stays at the limit.
2. Overwriting an existing key must not evict anything.
3. `Keys` and `Len` must always agree.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(2); Put(a,1); Put(b,2); Put(c,3); Get("a")
Output: 0, false
```

**Example 2:**

```
Input:  New(2); Put over a,b,c,d,e; Len()
Output: 2
```

**Example 3:**

```
Input:  New(3); Put over a,b,c,d; Keys()
Output: [b c d]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Two structures, one invariant** | An index and a map must be evicted from together or they drift apart. |
| 2 | **Reachable memory is not garbage** | The map keeps the value alive; the collector never sees a leak. |
| 3 | **A stale hit is worse than a miss** | The eviction list says the entry is gone, `Get` still serves it. |

## Hint

The oldest key is dropped from the order list. What still holds its value?

## Validate

```bash
make verify
```
