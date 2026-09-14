# The Pool That Remembers Too Much

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Pooling the log-line buffers cut allocations to near zero, and then the log lines started growing. The first request of a connection renders fine; every one after it carries the previous payload glued to its front. The pool is doing its job — it hands back exactly the buffer you gave it, contents and all.

## Task

Fix the single planted bug in [poolnoresetbug.go](poolnoresetbug.go):

1. Find and fix the one bug so a recycled buffer comes back with length zero.
2. The recycled capacity must be preserved — that is the whole point of the pool.
3. A `Get` on an empty pool must still return a fresh buffer with capacity 64.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Render(p, "a", "1") on a fresh pool
Output: "a=1"
```

**Example 2:**

```
Input:  Render(p, "b", "2") right after the call above
Output: "b=2"
```

**Example 3:**

```
Input:  RenderAll(p, ["a" "b" "c"], ["1" "2" "3"])
Output: ["a=1" "b=2" "c=3"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A pool recycles memory, not state** | Whoever takes the object out is responsible for its contents being usable. |
| 2 | **`b[:0]` versus `nil`** | Reslicing to zero length keeps the backing array; assigning nil throws the capacity away. |
| 3 | **Reset on Get or on Put** | Either works, but pick one; resetting in neither place is the bug, in both is waste. |

## Hint

The buffer coming off the free list has the right capacity and the wrong length.

## Validate

```bash
make verify
```
