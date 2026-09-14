# The Worker That Ignored the Group Context

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A search request fans out to every index shard at once. When one shard is down the request cannot be answered, so the group context exists to stop the other shards mid-scan. Instead, a failed shard now leaves the survivors scanning to completion, and the cluster burns CPU on results nobody will read.

The code in [searchfanout.go](searchfanout.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SearchShards` so that:

1. Each worker runs under the context `errgroup.WithContext` returned, not the caller's context.
2. The first shard failure cancels every other shard, which observe `context.Canceled`.
3. Successful hits are concatenated in shard order.
4. An empty shard list returns `ErrNoShards`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SearchShards(ctx, 3 healthy shards)
Output: ["hit-0" "hit-1" "hit-2"], nil
```

_Explanation:_ results keep shard order regardless of who answers first.

**Example 2:**

```
Input:  SearchShards(ctx, nil)
Output: nil, ErrNoShards
```

**Example 3:**

```
Input:  SearchShards(ctx, [down, scanning, scanning])
Output: nil, errShardDown
```

_Explanation:_ both scanning shards stop with `context.Canceled`.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`errgroup.WithContext`** | Returns a derived context cancelled on the first non-nil error from any `Go` func. |
| 2 | **Using the group context** | The cancellation only reaches workers that actually run under `gctx`. |
| 3 | **Fan-out result ordering** | Writing into a pre-sized slice by index keeps order without a mutex. |

## Hint

`gctx` is checked once, up front, and then never reaches a worker. Which context is the first failure supposed to cancel?

## Validate

```bash
make verify
go test -race ./...
```
