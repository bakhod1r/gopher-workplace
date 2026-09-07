# Expired Session Sweep

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

Session storage is sharded, and a nightly sweep removes expired sessions. Scanning a shard is an index range read; deleting is a write with a different cost profile, so the two want different pool sizes. Chaining two pools with a channel lets deletion start on shard one while shard four hundred is still being scanned — and keeps the two rates independent.

## Task

Implement the stubbed function in [sessioncleanup.go](sessioncleanup.go) so that:

1. Scan the shards with `scanners` goroutines and delete the expired IDs with `deleters` goroutines (a size below 1 means 1).
2. Join the pools with a channel so deletion overlaps scanning.
3. Return `Scanned` (the number of expired IDs found) and `Deleted` sorted.
4. The first scan or delete error cancels both pools and is returned with a zero report.
5. Return `ctx.Err()` with a zero report for an already-finished context, and an empty report when nothing is expired.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SweepSessions(live ctx, ["s1"], 2, 2, scan, del)
Output: {Scanned:2 Deleted:["s1/a" "s1/b"]}, nil
```

**Example 2:**

```
Input:  SweepSessions(live ctx, ["s1" "bad-s2"], 2, 2, scan, del)
Output: {}, errScan
```

**Example 3:**

```
Input:  SweepSessions(cancelled ctx, ["s1"], 2, 2, scan, del)
Output: {}, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Chained pools | Stage 1 is a pool, stage 2 is a pool, and the channel between them decouples their rates. |
| 2 | Closing the middle channel | Only after *every* scanner has finished — `scanPool.Wait(); close(sessions)` in its own goroutine. |
| 3 | Fan-out from one job | A scanner emits many sessions per shard, so the second stage sees more items than the first. |
| 4 | One cancel for two pools | A single derived context stops scanning and deleting together. |

## Hint

Three goroutine groups and two closes: the feeder closes `shardCh`, and a dedicated goroutine closes `sessionCh` after the scanner pool's `Wait`.

## Validate

```bash
make verify
```
