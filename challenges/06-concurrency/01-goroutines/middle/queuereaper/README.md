# Queue Reaper

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

A janitor job purges expired dead-letter queues every hour. The broker's admin API is rate limited and will start rejecting calls if the reaper hits it with every queue at once, so the fan-out is capped. Consumers occasionally hold a queue open, which fails that purge without affecting the others.

## Task

Implement the exported function(s) in [queuereaper.go](queuereaper.go) so that:

1. Purge each queue in its own goroutine, joined with a `sync.WaitGroup`.
2. Cap concurrency with a buffered channel used as a semaphore: acquire a slot before `purge`, release it with a `defer`.
3. Treat `maxParallel <= 0` as unlimited — no semaphore at all.
4. Add reaped counts into an `atomic.Int64`; collect failed queue names under a mutex and sort them.
5. Return `0, []string{}` for an empty queue list, and leave nothing in flight when the function returns.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  PurgeQueues([]string{"ab", "cde"}, 2, purge)
Output: 5, []
```

**Example 2:**

```
Input:  PurgeQueues([]string{"ab", "locked"}, 2, purge)
Output: 2, [locked]
```

**Example 3:**

```
Input:  PurgeQueues(nil, 4, purge)
Output: 0, []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Bounded spawning** | A buffered channel of capacity N admits at most N goroutines into the critical section at a time. |
| 2 | **Acquire/release with `defer`** | Releasing in a `defer` is what keeps the slot from leaking on the error path. |
| 3 | **Atomic accumulation** | The reaped total is a scalar written by every worker. |
| 4 | **Optional limit** | A nil channel means "no gate"; branch on it rather than faking an infinite buffer. |

## Hint

Acquire the semaphore **inside** the goroutine, not before `go`. Acquiring in the loop would block the spawning loop itself, which is a different (and slower) design.

## Validate

```bash
make verify
```
