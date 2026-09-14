# The Concurrency Limiter Runs Dry After A Few Failures

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A service limited to four concurrent upstream calls handles a burst of upstream errors, and afterwards refuses every request with "no slot available" — even when completely idle. Each failed task walked out with a slot in its pocket. It takes exactly as many failures as there are slots to wedge the service permanently.

## Task

Fix the single planted bug in [semaphorereleasebug.go](semaphorereleasebug.go):

1. Find and fix the one bug so the slot is returned however `fn` ends.
2. A panicking task must also return its slot, and the panic must still propagate.
3. `fn`'s error must still be returned unchanged, and rejection behaviour must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Do(func() error { return nil })
Output: nil, Free() back to capacity
```

**Example 2:**

```
Input:  Do(func() error { return errBoom })
Output: errBoom, Free() back to capacity
```

**Example 3:**

```
Input:  three failing Do calls on a 1-slot semaphore
Output: errBoom each time, never ErrRejected
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Acquire, then `defer` release** | Pair them on adjacent lines so no later `return` can separate them. |
| 2 | **Panics are an exit path too** | An explicit release before `return` still leaks when the body panics. |
| 3 | **Slow leaks under load** | Only the error path leaks, so the limiter degrades exactly when the system is already unhealthy. |

## Hint

Count the exit paths from `Do`, then count the releases.

## Validate

```bash
make verify
```
