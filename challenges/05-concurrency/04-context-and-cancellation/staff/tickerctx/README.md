# Ticker Context

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Health pollers outlive almost everything else in the process, which makes them the last thing a shutdown waits for. One that cannot be stopped holds the process past its grace period — and keeps probing a dependency the operator is deliberately taking down.

The code in [tickerctx.go](tickerctx.go) compiles, polls at the right interval and stops its ticker. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Poll` so that:

1. `check` runs once per interval while the context is live.
2. Cancelling the context returns from `Poll` promptly, and no further checks run.
3. The returned count matches the number of checks made.
4. An already-cancelled context makes no checks at all.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
60ms deadline, 10ms interval  => a handful of checks, then returns
```

**Example 2:**

```
cancel() between ticks        => returns at once
```

**Example 3:**

```
already-cancelled context     => 0 checks
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A ticker channel never closes** | `for range ticker.C` has no exit; `Stop` does not close it either. |
| 2 | **`select` gives the loop an exit** | Ticks and cancellation as two arms is the shape every periodic loop needs. |
| 3 | **`defer ticker.Stop()`** | Already correct here — it releases the ticker, it does not end the loop. |
| 4 | **Shutdown grace periods** | The orchestrator's patience is the real deadline for every background loop. |

## Hint

`for range ch` ends when `ch` is closed. What closes a `time.Ticker`'s channel?

## Validate

```bash
make verify
go test -race ./...
```
