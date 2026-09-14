# The Weighted Limiter Admits Far More Than Its Limit

## Intuition

A weighted semaphore's invariant is on the total: the sum of everything admitted must stay within the limit. Comparing each request against the limit in isolation checks only that no single request is absurd, and lets any number of reasonable ones through.

## Approach

1. Compare the request against the remaining budget.

## Solution

```go
if w.held+n > w.limit {
	return false
}
```

This also subsumes the oversized-request case: with `held == 0`, `n > limit` still fails.

## Walkthrough

With a limit of 4, the buggy version admits `3` and then admits `3` again — 6 units in flight against a budget of 4 — because each request, on its own, is no larger than the limit. The concurrency test measures the peak rather than the individual decisions, which is the property the system actually cares about.

Note that `TryAcquire` is the easy half. A blocking `Acquire` on the same structure has to decide what happens when a large request cannot fit while small ones keep arriving; admitting the small ones is throughput-optimal and starves the large one indefinitely. `golang.org/x/sync/semaphore` answers this with a FIFO waiter queue: a blocked large request stops later small ones from jumping ahead.

## Pitfalls

- Comparing with `>=`, which refuses the request that exactly fills the budget — a limiter that can never reach its own limit.
- Checking under the lock and mutating outside it, so two goroutines both see room.
- Releasing a different weight than was acquired; the counter drifts and the limit stops meaning anything.
