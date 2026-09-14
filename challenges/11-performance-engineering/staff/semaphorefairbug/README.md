# The Weighted Limiter Admits Far More Than Its Limit

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A limiter is supposed to cap the bytes buffered in flight at a fixed budget. Under load the process buffers several times that and runs out of memory. Each individual request is checked against the limit and each one fits — what is never checked is the total of the ones already admitted.

## Task

Fix the single planted bug in [semaphorefairbug.go](semaphorefairbug.go):

1. Find and fix the one bug so the admitted weight never exceeds the limit.
2. A request that exactly fills the remaining budget must still be admitted.
3. A single request larger than the whole limit must still be refused.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  limit 4; TryAcquire(3); TryAcquire(3)
Output: true, then false
```

**Example 2:**

```
Input:  limit 4; TryAcquire(1); TryAcquire(3)
Output: true, true
```

**Example 3:**

```
Input:  limit 4; TryAcquire(5)
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check against the remainder** | The question is `held + n <= limit`, not `n <= limit`. |
| 2 | **Weighted vs counting semaphores** | With weights, admission depends on what is already in flight, not on a slot count. |
| 3 | **Test the accumulation** | One request always fits; the bug only exists from the second one onward. |

## Hint

The condition never mentions what is already held.

## Validate

```bash
make verify
```
