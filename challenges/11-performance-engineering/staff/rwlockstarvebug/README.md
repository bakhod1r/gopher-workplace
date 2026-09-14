# A Read-mostly Table That Lets One Reader In At A Time

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The table is guarded by an `RWMutex` and the reads still queue: every request on every worker waits for the one before it, and the mutex profile shows the read path as the top contention site. Writes happen a few times an hour. The read path is taking the exclusive lock, so the reader-writer mutex is behaving as a plain mutex with extra overhead.

## Task

Fix the single planted bug in [rwlockstarvebug.go](rwlockstarvebug.go):

1. Find and fix the one bug so any number of `Get` calls can be in progress at once.
2. Writes must still exclude readers and other writers.
3. Do not change the return values.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Get("a") on {a:1}
Output: 1, true
```

**Example 2:**

```
Input:  four concurrent readers
Output: all four inside at once
```

**Example 3:**

```
Input:  Get while another reader holds the read lock
Output: returns immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`RLock` vs `Lock`** | Only `RLock` is shared; `Lock` is exclusive whatever the surrounding type is called. |
| 2 | **Read-mostly workloads** | The win comes entirely from readers overlapping; take that away and `RWMutex` is strictly worse than `Mutex`. |
| 3 | **Contention is invisible in a CPU profile** | Blocked goroutines burn no CPU — look at the mutex or block profile. |

## Hint

Compare the lock the read path takes with the one the write path takes.

## Validate

```bash
make verify
```
