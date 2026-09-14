# Hedged Query Abort

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

To cut tail latency the read path hedges: it asks every replica the same question at once and uses the first answer back. The losers are then pure waste, and they must be told to stop — each replica's request is given an `abort` channel and watches it while it works.

Cancellation is a **broadcast**. One winner has to stop N−1 losers, and every one of them must hear it. Signalling on a channel is not broadcast: a value sent on a channel is consumed by exactly one receiver, and the rest never see it. At a fan-out of 8, hedging a few thousand reads a second, that leaks thousands of goroutines a second — each pinning its stack and everything its request captured.

The code in [hedgeabort.go](hedgeabort.go) compiles and returns the right answer. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Query` so that:

1. The first answer to arrive is returned.
2. **Every** losing replica observes the abort — all N−1 of them, not one.
3. When `Query` returns, no goroutine it started is still alive.
4. A thousand hedged queries at a fan-out of 8 leave the goroutine count at its baseline (`runtime.NumGoroutine()`).
5. It works for a fan-out of one, where there are no losers at all.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Query([]string{"eu", "us"}, ask) => the first answer to arrive
```

**Example 2:**

```
fan-out of 64, one winner => the other 63 replicas all observe the abort
```

**Example 3:**

```
Query(nil, ask) => Answer{}, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Send is point-to-point** | A value on a channel is taken by exactly one receiver; the others never learn it happened. |
| 2 | **Close is the broadcast** | A closed channel makes *every* pending and future receive return immediately — the only one-to-many signal channels offer. |
| 3 | **Receiving from a closed channel** | Yields the zero value forever, so `<-abort` unblocks every watcher, however many there are. |
| 4 | **Goroutine leak** | A goroutine parked on a receive that will never fire is never collected; it holds its stack and captured memory for the life of the process. |
| 5 | **Signal channels carry no data** | `chan struct{}` costs nothing per signal — the *event* is the close, not a value. |

## Hint

Count the receivers waiting on `abort` when the winner returns, then count how many of them a single send can possibly wake.

## Validate

```bash
make verify
go test -race ./...
```
