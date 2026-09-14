# Background Leak

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A query fans out to one worker per shard. Each worker gets its own per-shard timeout so a single slow shard cannot hold the request open — but the request's own cancellation is the outer bound. When the caller gives up (the client hung up, the deadline passed, a sibling shard failed), every worker must stop.

A worker that outlives its request is not idle: it holds a database connection and a result buffer for an answer nobody will ever read. Under load those accumulate until the pool is exhausted.

The code in [backgroundleak.go](backgroundleak.go) compiles and applies the per-shard timeout correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Fanout` so that:

1. Every shard runs, and `Fanout` returns when all of them are done.
2. Each shard still has its own `perShard` timeout, reported as `DeadlineExceeded`.
3. Cancelling the request stops every shard worker promptly.
4. A request deadline bounds the shards even when `perShard` is far longer.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Fanout(ctx, 8, time.Minute, work)      => 8 workers run to completion
```

**Example 2:**

```
perShard = 20ms, work waits            => every shard sees DeadlineExceeded
```

**Example 3:**

```
cancel() with perShard = 1h            => every worker stops at once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Contexts form a tree** | Cancellation flows from parent to child, and only along edges you actually created. |
| 2 | **`context.Background()` has no parent** | Deriving from it detaches the work from the request — deliberately, and here accidentally. |
| 3 | **Timeouts compose** | A child timeout can only ever shorten the effective deadline, never extend the parent's. |
| 4 | **Detachment is a decision** | Sometimes you *want* it — then say so with `context.WithoutCancel`, not by reaching for `Background`. |

## Hint

Look at what the per-shard context is derived from. Which context's `Done` does the shard worker end up watching?

## Validate

```bash
make verify
go test -race ./...
```
