# Database Connection Pool

## Intuition

A buffered channel used as a semaphore enforces exactly one number: its capacity. Every other line here — the acquire, the deferred release, the wait group — is correct and does nothing useful when the capacity is as large as the workload.

## Approach

1. Ask when the acquire can block: only when the buffer is full.
2. The buffer holds `len(queries)` slots and at most `len(queries)` are ever taken.
3. Size it by `limit` instead.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	connections := make(chan struct{}, limit)
	// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

Eight queries with `limit` 2. The buggy pool has eight slots, so all eight acquires succeed instantly, eight goroutines start, and eight connections hit the database at once — the report is fast right up to the point where it exhausts the shared budget and everything else starts failing. Sized to `limit`, the third acquire finds the buffer full and the *loop itself* blocks there; only when a running query returns its slot does the next one start. The results are identical; the load is not.

## Pitfalls

- Any input-derived size (`len(queries)`, `len(queries)/2`): the limit then scales with the very thing it is meant to bound.
- Clamping `limit` after the `make`, leaving a zero-capacity channel — the acquire then blocks for ever because nobody is receiving yet.
- Moving the acquire inside the goroutine: connections stay bounded, goroutines do not.
- Releasing with `defer wg.Done()` alone and forgetting `<-connections`, which wedges the loop after `limit` queries.
