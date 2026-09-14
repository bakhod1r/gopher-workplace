# Shutdown Barrier

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The barrier holds every worker at the start line until the fleet is ready, and releases them all at once. The same type carries the shutdown signal that every worker watches.

"All at once" is the contract. A barrier that releases one worker and leaves the rest waiting is not merely slow — it is a shutdown that never completes, because the process waits for workers that were never told to stop.

The code in [shutdownbarrier.go](shutdownbarrier.go) compiles and releases a worker that is waiting. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Release` so that:

1. `Wait` blocks until the barrier is released.
2. One `Release` frees every waiting worker — all 1_000 of them.
3. Workers that arrive *after* the release pass straight through.
4. `Release` returns without waiting for anybody, and a second call is harmless.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
1000 workers waiting; Release()  => all 1000 proceed
```

**Example 2:**

```
Release(); then Wait()            => returns immediately
```

**Example 3:**

```
Release(); Release()              => harmless
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A send has exactly one receiver** | It is a hand-off, not a broadcast. |
| 2 | **Close is the broadcast** | A closed channel is permanently ready for every receiver, present and future. |
| 3 | **Signals are not values** | The barrier carries no data; `chan struct{}` plus `close` is the whole mechanism. |
| 4 | **`sync.Once` for a one-shot** | Closing twice panics, so the idempotence has to be enforced. |

## Hint

A thousand workers are blocked in `<-b.gate`. How many of them does one send satisfy?

## Validate

```bash
make verify
go test -race ./...
```
