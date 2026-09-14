# Shard Reindex Workers

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The search platform reindexes shards with a fixed worker pool and streams one result per shard back to the caller. The caller `range`s over the returned channel, so the **close is the protocol**: it is the only signal that says "every shard is done".

Closing a channel is the one channel operation with no safe race. A send on a closed channel is not a dropped message or a stale read — it is an immediate panic that takes the process down. So the close must be sequenced strictly after the last send, and the only thing that knows when that has happened is the `WaitGroup`.

The code in [shardworkers.go](shardworkers.go) compiles, has the right worker loop, the right `wg.Add` placement, and does call both `wg.Wait()` and `close(out)`. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Reindex` so that:

1. Every shard produces exactly one `Result` on `out`.
2. `out` is closed exactly once, and only after **every** worker has stopped sending.
3. No send ever happens on a closed channel.
4. 100,000 shards run through a pool of 8 with a **goroutine count bounded by the pool** (`runtime.NumGoroutine()`).
5. No goroutine outlives the run, including for an empty job feed.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Reindex(jobs(8), 4, index) => 8 results, then out closes
```

**Example 2:**

```
Reindex(jobs(0), 4, index) => out closes immediately with no results
```

**Example 3:**

```
Reindex(jobs, 0, index) => workers collapses to 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Close is a synchronisation point** | A send on a closed channel panics; there is no benign version of that race. |
| 2 | **Ordering with WaitGroup** | `wg.Wait()` and the `close` must be in the *same* goroutine, in that order, to be sequenced at all. |
| 3 | **Who owns the close** | The producer side owns it — never a receiver, never a bystander goroutine. |
| 4 | **Concurrent statements are unordered** | Two goroutines started next to each other have no ordering relationship whatsoever. |
| 5 | **Fixed worker pool** | Goroutine count follows `workers`, never the number of shards. |

## Hint

Both `wg.Wait()` and `close(out)` are present, and each is correct in isolation. Ask what — if anything — orders the second with respect to the first, given where each one runs.

## Validate

```bash
make verify
go test -race ./...
```
