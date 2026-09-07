# Cold Storage Shard Backup

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

The nightly backup pushes every database shard to cold storage. Shards vary wildly in size, so a fixed pool of uploaders pulls names off a queue instead of one goroutine per shard. Each uploader reports back on a shared results channel; the collector turns that stream into one report, sorted by shard name so two runs of the same backup produce byte-identical output.

## Task

Implement the stubbed function in [shardbackupfanin.go](shardbackupfanin.go) so that:

1. Fan the shard names out to `workers` uploader goroutines (a count below 1 means 1).
2. Fan the `ShardUpload` results back in over a single channel and collect them.
3. Return the uploads sorted by `Shard`.
4. Return `ctx.Err()` with a nil slice when the caller's context is already finished.
5. On the first upload error, cancel the pool and return that error with a nil slice; return `nil, nil` when there is nothing to back up.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  BackupShards(live ctx, ["users" "orders"], 2, upload)
Output: [{orders 60} {users 50}], nil
```

**Example 2:**

```
Input:  BackupShards(live ctx, ["users" "corrupt-9"], 3, upload)
Output: nil, errUpload
```

**Example 3:**

```
Input:  BackupShards(cancelled ctx, ["users"], 2, upload)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Fan-out | N workers ranging over one jobs channel share the queue; the channel is the load balancer. |
| 2 | Fan-in | Every worker sends to one results channel, and a closer goroutine (`wg.Wait()` then `close`) ends the collector's `range`. |
| 3 | Closing exactly once | Only the closer goroutine closes `results`; a worker closing it would panic the others. |
| 4 | Sorting for determinism | Fan-in order is scheduler order, so sort before returning if callers compare output. |

## Hint

Three goroutine groups: a feeder that closes `jobs`, the worker pool, and a closer that does `wg.Wait(); close(results)`. Collect on the calling goroutine, then `sort.Slice`.

## Walkthrough note

The collector must run while the workers are still sending, otherwise the unbuffered results channel deadlocks.

## Validate

```bash
make verify
```
