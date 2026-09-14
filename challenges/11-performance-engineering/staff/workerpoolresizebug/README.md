# Shrinking The Pool Adds Workers Instead Of Removing Them

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The ingest pool is resized as load moves, and the autoscaler calls it several times an hour. Concurrency only ever climbs: after a shrink from eight workers to two, ten jobs run at once. Shutdown never completes either — the process hangs waiting for goroutines that belong to a size nobody configured any more.

## Task

Fix the single planted bug in [workerpoolresizebug.go](workerpoolresizebug.go):

1. Find and fix the one bug so a resize retires the current generation of workers before starting the next.
2. `Resize` must return only once the retired workers have left, so the new size is the pool's real concurrency ceiling.
3. Growing must still work, jobs submitted after a resize must still run, and `Close` must return.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(4); Resize(1); run 40 jobs; peak concurrency
Output: 1
```

**Example 2:**

```
Input:  New(1); Resize(4); submit 4 blocking jobs
Output: all 4 run at once
```

**Example 3:**

```
Input:  New(4); Resize(2); Resize(3); Close()
Output: returns once every worker has stopped
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Closing is the stop signal** | Replacing a stop channel signals nobody; the workers are still selecting on the old one. |
| 2 | **Goroutine lifetime is owned** | Whoever starts a generation of goroutines has to end it, or the leak is permanent. |
| 3 | **Concurrency ceilings** | A ceiling only holds if the workers above it are gone before the new ones start. |

## Hint

The retired workers are waiting on a channel — what happened to it?

## Validate

```bash
make verify
```
