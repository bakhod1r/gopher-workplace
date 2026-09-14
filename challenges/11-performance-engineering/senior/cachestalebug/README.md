# The Cached Total Stops Tracking The Data

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Caching the derived total made the read path free, and now the number on the dashboard is frozen at whatever it was the first time anyone looked. Deleting a symbol updates it; adding or changing one does not. The write path that runs most often is the one that forgot to tell the cache.

## Task

Fix the single planted bug in [cachestalebug.go](cachestalebug.go):

1. Find and fix the one bug so `Set` invalidates the cached total.
2. The cache must still work — two reads with no write between them must not recompute.
3. `Delete` must keep behaving as it does.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Set("a",1); Total(); Set("a",5); Total()
Output: 1, then 5
```

**Example 2:**

```
Input:  Set("a",2); Total(); Set("b",3); Total()
Output: 2, then 5
```

**Example 3:**

```
Input:  Set("a",2); Set("b",3); Total(); Delete("b"); Total()
Output: 5, then 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every mutation invalidates** | A cache is only correct if *all* writers know about it, not most of them. |
| 2 | **Invalidate at the write** | Cheaper and safer than recomputing eagerly, and it keeps the read path free. |
| 3 | **Funnel the writes** | Route mutations through one place so a new writer cannot forget the invalidation. |

## Hint

Compare `Set` with `Delete`.

## Validate

```bash
make verify
```
