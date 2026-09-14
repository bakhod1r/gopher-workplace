# The Critical Section That Does The Work

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The memo cache in front of the pricing engine was supposed to turn a 40ms computation into a map lookup. Under load the service instead behaves as if it had one CPU: the mutex profile shows almost all wall time waiting on a single lock, and a compute function that consults the cache for a value it produced a moment ago hangs the request outright.

## Task

Fix the single planted bug in [lockgranularitybug.go](lockgranularitybug.go):

1. Find and fix the one bug so the expensive computation runs outside the cache's critical section.
2. The lock must still be held for the map read, the miss count and the store.
3. `Get` must return the same values as before, and the cache must stay race-free.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  c := NewCache(func(k string) int { return len(k) }); c.Get("abcd")
Output: 4
```

**Example 2:**

```
Input:  the same cache; c.Get("abcd") again; c.Misses(), c.Len()
Output: 1, 1
```

**Example 3:**

```
Input:  four goroutines each missing on a different key at the same time
Output: all four computations run concurrently
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What the lock actually protects** | Only the map and the counter are shared; the computation reads nothing that needs guarding. |
| 2 | **Critical section length is throughput** | A lock held for 40ms caps the whole service at 25 operations per second, however many cores it has. |
| 3 | **`sync.Mutex` is not re-entrant** | A callback that reaches back into the cache while the lock is held deadlocks, not blocks briefly. |
| 4 | **Duplicate work is the trade** | Releasing the lock allows two goroutines to compute the same key; for a pure function that is cheaper than serialising everything. |

## Hint

Everything between the two `Unlock` calls in a correct version of `Get` should touch only `c.data` and `c.misses`.

## Validate

```bash
make verify
```
