# Waiting for many futures

**Level:** middle  
**Topic:** 06-design-patterns-in-go — futures and promises

## Context

One future is easy. N futures raise two questions the single case hides: what
order do the results come back in, and which of several failures is *the* error?
Both answers must be independent of scheduling, or the same program produces
different errors on different runs and nobody can reproduce a bug report.

The rule here: results keep argument order, and the reported error is the first
one **by position**, not the first to arrive.

## Task

Implement the stubs in [futureall.go](futureall.go):

1. `Wait` — resolve every future, return the values in argument order; on any
   failure return `nil` and the earliest failing position's error. It waits for
   all of them even after seeing a failure.
2. `WaitAny` — return the index, value and error of whichever future resolves
   first, without waiting for the rest; `(-1, 0, nil)` for no futures.
3. `Collect` — start every `fn` concurrently and wait for them all, with the same
   ordering and error rules as `Wait`.

`Start` and `Get` are already written; build on them.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Wait(ok(1), ok(2), ok(3))
Output: [1 2 3], nil
```

**Example 2:**

```
Wait(ok(1), slowFail(errA), fastFail(errB))
Output: nil, errA — position beats completion time
```

**Example 3:**

```
WaitAny(slow, fast)
Output: 1, fastValue, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Futures as values** | Once a future exists the work is already running; waiting is a separate act from starting, which is what lets N of them overlap. |
| 2 | **Deterministic aggregation** | Indexing results by position removes scheduling from the output — no mutex, no ordering surprises. |
| 3 | **First error, defined** | "First" must be defined by something stable. Position is stable; completion time is not. |
| 4 | **All-or-nothing results** | Returning `nil` values alongside an error stops a caller from half-using a partial result. |
| 5 | **Draining before returning** | Abandoning unfinished futures leaks the goroutines behind them; the work was already paid for. |
| 6 | **Fan-in with a buffered channel** | `WaitAny` needs one goroutine per future and a buffer of `len(futures)`, so the losers can send and exit instead of blocking forever. |
| 7 | **Repeatable reads** | `Get` reads a resolved future, so `Wait` over the same futures twice gives the same answer. |

## Hint

`Wait` needs no channel of its own: `Get` blocks, so a plain loop over the futures
collects everything, and a second pass — or a "lowest index seen" variable — picks
the error.

## Validate

```bash
make verify
```
