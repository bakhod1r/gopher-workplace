# The Read Lock Taken Twice

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The endpoint registry is read constantly and written rarely, so it sits behind
an `RWMutex`. The aggregate `Total` was written to reuse the existing per-key
read path rather than duplicate the map access. In staging, where nothing
writes, it is fine. In production, a single metrics push during a scrape can
wedge the whole scrape goroutine permanently.

## Task

Fix the single planted bug in [rwlockstarvebug.go](rwlockstarvebug.go):

1. Make `Total` read each counter without acquiring the read lock a second
   time.
2. The sum must still be taken under one consistent read.
3. `Total` must complete even while a writer is queued behind it.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  r := NewRegistry(); r.Set("/a", 3); r.Set("/b", 4); r.Total()
Output: 7
```

**Example 2:**

```
Input:  NewRegistry().Total()
Output: 0
```

**Example 3:**

```
Input:  50 endpoints valued 0..49, a writer queued mid-scan, then Total()
Output: 1225
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.RWMutex` is not reentrant** | A goroutine holding `RLock` may not take `RLock` again. |
| 2 | **Writer preference** | A blocked writer stops new readers from entering, which is what turns the nesting into a deadlock. |
| 3 | **Locked helpers versus public methods** | Code that already holds the lock must call the unlocked form, never the public one. |

## Hint

`Total` already holds what it needs; ask what `Get` does before reading the
map.

## Validate

```bash
make verify
```
