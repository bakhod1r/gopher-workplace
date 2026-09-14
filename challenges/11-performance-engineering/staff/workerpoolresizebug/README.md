# The Resize That Only Adds

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The autoscaler retunes the worker pool every few seconds against the current queue depth. Under a stable load the pool behaves; under a load that oscillates, the process ends the hour with far more runnable goroutines than any size the autoscaler ever asked for, the scheduler spends its time on context switches, and a clean shutdown never completes.

## Task

Fix the single planted bug in [workerpoolresizebug.go](workerpoolresizebug.go):

1. Retire the workers from the previous size before starting the new ones.
2. `Live` must equal the size most recently requested, whether the pool grew or shrank.
3. `Shutdown` must join every worker the pool has ever started and return promptly.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  p.Resize(3); p.Live()
Output: 3
```

**Example 2:**

```
Input:  p.Resize(4); p.Resize(1); p.Live()
Output: 1
```

**Example 3:**

```
Input:  p.Resize over 2, 5, 3, 8, 1, 4; p.Live() after each
Output: 2, 5, 3, 8, 1, 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Goroutine lifecycle** | A goroutine you lose the handle to is not stopped; it is unreachable and still scheduled. |
| 2 | **Stop channels and `WaitGroup`** | Closing the stop channel asks a worker to leave; the `WaitGroup` is how you know it did. |
| 3 | **Observable concurrency** | A live-worker counter turns "too many goroutines" into an assertion instead of a hunch. |

## Hint

Forgetting a worker and stopping a worker are not the same operation, and the pool already has a method for one of them.

## Validate

```bash
make verify
```
