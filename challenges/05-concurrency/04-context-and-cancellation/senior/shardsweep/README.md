# Each Shard Inherits the Last One's Grave

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A maintenance sweep visits every shard in turn, each under its own budget derived from the sweep's context. Operators report that the sweep only ever touches the first shard: everything after it fails instantly with `context.Canceled`, even on a healthy cluster.

The code in [shardsweep.go](shardsweep.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SweepShards` so that:

1. Every shard's context is derived from the caller's context, not from another shard's.
2. Each shard carries the `perShard` budget as its deadline.
3. Releasing one shard's budget leaves the next shard unaffected.
4. The row counts are summed; the first failure stops the sweep and is returned.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SweepShards(ctx, 3 shards, time.Second, ok task)
Output: 30, nil
```

_Explanation:_ ten rows per shard.

**Example 2:**

```
Input:  SweepShards(ctx, 4 shards, time.Second, shard-2 locked)
Output: 20, errShardLocked
```

**Example 3:**

```
Input:  SweepShards(cancelled ctx, 3 shards, time.Second, ok task)
Output: 0, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Siblings, not a chain** | Per-iteration contexts are children of one parent, never of each other. |
| 2 | **What `cancel()` reaches** | It ends the context and everything derived from it, however far down. |
| 3 | **Carrying state across iterations** | A variable updated in a loop is the easiest way to build an accidental chain. |

## Hint

Trace the value of `parent` on the second pass through the loop, and what happened to that context on the first.

## Validate

```bash
make verify
go test -race ./...
```
