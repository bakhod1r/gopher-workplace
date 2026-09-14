# At Most n Goroutines At Once

**Level:** staff
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A crawler launched a goroutine per URL and opened ten thousand sockets at once, which the operating system refused. A worker pool would work, but the task list is already in memory and a counting semaphore is smaller.

## Task

Implement [boundedwork.go](boundedwork.go):

1. Run every non-nil task, with at most `limit` running at the same time.
2. Return only after all tasks have finished.
3. Treat a limit below 1 as 1, and leak no goroutines.

Replace the stub body in [boundedwork.go](boundedwork.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Run(100 tasks, 4)
Output: all 100 run, never more than 4 at once
```

**Example 2:**

```
Input:  Run(tasks, 0)
Output: all run, one at a time
```

_Explanation:_ A bad limit is clamped, not obeyed.

**Example 3:**

```
Input:  Run([nil, f, nil], 2)
Output: f runs once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Counting semaphores** | A buffered channel of capacity n admits n holders; the send blocks the rest. |
| 2 | **Acquire before launching** | Taking the slot in the caller is what bounds live goroutines, not just live work. |
| 3 | **WaitGroup plus semaphore** | The semaphore bounds concurrency; the WaitGroup establishes completion. |

## Hint

Send into the semaphore before starting the goroutine, and release it with a deferred receive.

## Validate

```bash
make verify
```
