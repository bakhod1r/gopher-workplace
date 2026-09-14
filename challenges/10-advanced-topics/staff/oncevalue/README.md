# Compute It Once, For Everyone

**Level:** staff
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A certificate is parsed lazily on first use and then read by every request. A hand-rolled double-checked flag looked right, raced under `-race`, and occasionally handed out a half-initialised value.

## Task

Implement [oncevalue.go](oncevalue.go):

1. Run the loader at most once, no matter how many goroutines call `Get` at the same time.
2. Cache both the value and the error — a failure must not be retried.
3. Stay race-free under `-race` and allocate nothing once warm.

Replace the stub body in [oncevalue.go](oncevalue.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Get() five times, loader succeeds
Output: loader ran once
```

**Example 2:**

```
Input:  Get() three times, loader fails
Output: loader ran once, same error each time
```

**Example 3:**

```
Input:  32 goroutines calling Get()
Output: loader ran once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.Once** | Do blocks every other caller until the first finishes, so the writes are visible afterwards. |
| 2 | **Caching failures** | Retrying inside Once is impossible by design; storing the error makes that explicit. |
| 3 | **Happens-before** | Once's guarantee is what makes the unsynchronised reads after Do safe. |

## Hint

Assign both results inside the `Do` closure, then return the fields.

## Validate

```bash
make verify
```
