# Two Atomic Operations Are Not One

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The request counter uses `atomic.Int64`, so there is no race to find and the race detector agrees. The number it reports is still short — a little at four workers, a lot at sixty-four. Both the load and the store are atomic; the increment between them is not.

## Task

Fix the single planted bug in [atomicreadmodifybug.go](atomicreadmodifybug.go):

1. Find and fix the one bug so no increment is lost under concurrency.
2. `Inc` must stay lock-free — no mutex.
3. Sequential use must keep working unchanged.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  CountConcurrently(8, 50000)
Output: 400000
```

**Example 2:**

```
Input:  CountConcurrently(1, 1000)
Output: 1000
```

**Example 3:**

```
Input:  CountConcurrently(0, 100)
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Read-modify-write must be one operation** | `Add` is atomic end to end; `Load` then `Store` has a window between them. |
| 2 | **Atomic types silence the race detector** | No race is reported because every individual access is atomic — the lost update is a logic bug. |
| 3 | **`CompareAndSwap` for the general case** | When the new value depends on the old in a way `Add` cannot express, loop on CAS. |

## Hint

Between the load and the store, another goroutine can do both.

## Validate

```bash
make verify
```
