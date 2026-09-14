# Nightly Rollup Collector

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The nightly rollup fans out one goroutine per shard and gathers every shard's report. The result channel is **unbuffered on purpose**: reports are large, and a buffer with one slot per shard would hold the entire fleet's rollup in memory simultaneously — the exact memory spike the streaming design exists to avoid.

That decision has a consequence. An unbuffered send does not complete until a receiver takes the value, so the collector must be *receiving while the producers are producing*. Any code that waits for the producers to finish before it starts receiving is asking two parties to each go first.

The code in [reportcollect.go](reportcollect.go) compiles, has a correct `wg.Add`/`wg.Done` pairing, closes the channel exactly once, and collects in the right order of statements — for a buffered channel. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Collect` so that:

1. Every shard's report is collected exactly once.
2. It works with the **unbuffered** result channel — do not add a buffer.
3. `Collect` returns rather than deadlocking, for one shard or twenty thousand.
4. No goroutine outlives the call; five hundred consecutive rollups leave the count at baseline (`runtime.NumGoroutine()`).
5. `out` is closed exactly once, after the last send.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Collect([]int{1, 2}, build) => two reports, one per shard
```

**Example 2:**

```
Collect(nil, build) => an empty slice
```

**Example 3:**

```
Collect(shards(20000), build) => 20000 reports, memory flat
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unbuffered send blocks until received** | The producer cannot finish, so `wg.Done()` is never reached, so `wg.Wait()` never returns. |
| 2 | **Deadlock is mutual waiting** | Collector waits for producers; producers wait for the collector. Each is individually reasonable. |
| 3 | **Close in its own goroutine** | `go func(){ wg.Wait(); close(out) }()` is the idiom that lets the collector range in the foreground. |
| 4 | **`for range` needs the close** | The collector's loop ends when the channel closes, which is why the close must still happen — just not before receiving. |
| 5 | **Streaming vs buffering** | Adding a buffer would "fix" the deadlock by reintroducing the memory spike the design rejected. |

## Hint

Follow one producer goroutine: it evaluates `build(s)`, then blocks in `out <- …`. Now ask which line of `Collect` is executing at that moment, and what it is waiting for.

## Validate

```bash
make verify
go test -race ./...
```
