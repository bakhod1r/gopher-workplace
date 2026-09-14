# One Slow Load Blocks Every Other Key

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A cache miss takes 200ms upstream. Under load, every request in the process waits behind whichever miss happens to be in flight — even requests for keys that are already cached, and even other misses that have nothing to do with it. The lock protects a map lookup that takes nanoseconds and is being held across a network call.

## Task

Fix the single planted bug in [lockgranularitybug.go](lockgranularitybug.go):

1. Find and fix the one bug so the loader runs without the lock held.
2. The map must still be written under the lock, and concurrent `Get` calls must stay race-free.
3. A hit must still be served from the cache without calling the loader.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Get("abc") on an empty cache
Output: 3, one entry cached
```

**Example 2:**

```
Input:  Get("a") twice
Output: the loader ran once
```

**Example 3:**

```
Input:  four concurrent misses on different keys
Output: all four loads run at the same time
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock the data, not the work** | A critical section should cover the shared state's read or write, and nothing slow. |
| 2 | **Duplicate work is the trade** | Releasing the lock lets two goroutines load the same key; that is usually cheaper than serialising everything. |
| 3 | **Re-check after re-locking** | Another goroutine may have filled the entry while you were loading. |

## Hint

Which of the three statements between the markers actually needs the lock?

## Validate

```bash
make verify
```
