# Source Order

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Change-data-capture streams from several shards are merged into one replay stream for the replica. Records from *different* shards are independent and may interleave freely. Records from *the same* shard are that shard's transaction order — reordering them makes the replica apply an update before the insert it depends on, and the corruption surfaces hours later as missing rows.

The code in [sourceorder.go](sourceorder.go) compiles, delivers every record, and closes when all sources close. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Merge` so that:

1. Every record from every source reaches the consumer exactly once.
2. Records from one source arrive in that source's original order.
3. Sources may still interleave with each other.
4. 16 shards × 10_000 records replay in shard order with no goroutine left behind.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Merge(shard0: 0,1,2)             => 0,1,2
```

**Example 2:**

```
Merge(shard0: 0,1, shard1: 0,1)  => any interleaving with each shard in order
```

**Example 3:**

```
Merge()                          => empty stream, closes immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Order lives in the goroutine** | Sequencing is guaranteed by one goroutine doing the sends in sequence. |
| 2 | **Concurrency is not parallel speedup here** | The bottleneck is the consumer; extra senders only shuffle. |
| 3 | **Fan-in shape** | One forwarding goroutine per source, a `WaitGroup`, one closer. |
| 4 | **Independent vs ordered axes** | Across sources: free. Within a source: total order. |

## Hint

Each record gets its own goroutine to perform the send. Once ten of them are runnable, what decides which one reaches the channel first?

## Validate

```bash
make verify
go test -race ./...
```
