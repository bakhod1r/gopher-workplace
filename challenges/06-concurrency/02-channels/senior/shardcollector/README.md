# Shard Count Collector

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

A capacity report asks every database shard for its row counts. Each shard streams its numbers on its own channel and finishes whenever it finishes, so a forwarder goroutine per shard merges everything into one results channel that the reporter drains and sorts.

With more than one shard the reporter dies instead of reporting.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [shardcollector.go](shardcollector.go) so that:

1. Every count from every shard is collected, none lost or duplicated.
2. The result is sorted ascending, and `nil` when no shard reported anything.
3. Shards are merged concurrently — a slow shard must not stop a fast one.
4. `CollectShards` never panics.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  shards [3] and [1,2]
Output: [1 2 3]
```

**Example 2:**

```
Input:  shards [5]
Output: [5]
```

**Example 3:**

```
Input:  no shards
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | One channel, one closer | With N senders no sender may close; the `wg.Wait()` goroutine exists precisely to be that single closer. |
| 2 | Close of a closed channel panics | Unlike a double `Unlock`, this is not merely bad style — the runtime cannot express "closed twice". |
| 3 | Fan-in shape | Forwarder per source, one merged channel, one waiter-closer, one drain loop in the caller. |
| 4 | Why one shard "worked" | With a single forwarder the redundant close happens first and the real one panics — the bug hides at N=1 in some orders and is always wrong. |

## Hint

Count the goroutines that can execute a `close(results)`. How many are allowed to?

## Validate

```bash
make verify
```
