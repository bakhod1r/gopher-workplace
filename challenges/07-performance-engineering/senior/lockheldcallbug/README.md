# The Lock That Outlives The Snapshot

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The registry copies its entries under the lock precisely so the callback can run without it — and the mutex profile still shows every writer queued behind `Range`. The snapshot exists; the release does not happen until the last callback returns. One slow callback stalls every writer in the process, and a callback that reads the registry deadlocks outright.

## Task

Fix the single planted bug in [lockheldcallbug.go](lockheldcallbug.go):

1. Find and fix the one bug so the lock is released as soon as the snapshot is taken.
2. `Range` must still visit every entry, and must not hold the lock when it returns.
3. A callback that calls back into the registry must work.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Range over {a:1, b:2}
Output: the callback sees a and b
```

**Example 2:**

```
Input:  a callback that calls r.mu.TryLock()
Output: it succeeds — the lock is free
```

**Example 3:**

```
Input:  a callback that calls r.Get(k)
Output: it returns the value instead of deadlocking
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`defer` unlocks at function end** | Correct for a short critical section, wrong when the function keeps working afterwards. |
| 2 | **Snapshot, release, then call out** | Never invoke code you do not control while holding a lock. |
| 3 | **The critical section is what you measure** | Contention is proportional to the time held, not to the number of `Lock` calls. |

## Hint

The snapshot is complete on the line above. When does the lock actually come off?

## Validate

```bash
make verify
```
