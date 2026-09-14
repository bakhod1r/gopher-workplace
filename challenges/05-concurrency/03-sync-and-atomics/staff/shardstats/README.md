# Sharded Ingest Counters

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

The ingest fleet used to tally events on a single `atomic.Int64`, and profiles showed every core fighting over that one word. The counter was sharded — one per worker — and the numbers stayed correct, but the throughput barely moved.

The tallies are right. The layout is not.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [shardstats.go](shardstats.go) so that:

1. Each shard tallies its own events and `Total` sums them.
2. Two neighbouring shards never occupy the same cache line.
3. 100_000 concurrent records across one shard per core lose nothing.
4. `Record` stays allocation-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  NewStats(4); Record(0)
Output: Total() = 1, Shard(0) = 1
```

**Example 2:**

```
Input:  NewStats(2); Record(5)
Output: Shard(1) = 1  (index wraps)
```

**Example 3:**

```
Input:  NewStats(0)
Output: one shard; Record(3) still tallies
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | False sharing | Cores exchange whole cache lines. Two counters in one line ping-pong that line between cores on every increment. |
| 2 | Sharding needs padding | Splitting the counter without spacing the shards moves the contention from the word to the line — the same stall, harder to see. |
| 3 | Padding is layout, not logic | `_ [CacheLine - 8]byte` changes no behaviour and no allocation count; it changes which core owns which line. |
| 4 | Correct but slow is still a bug | Every value assertion passes today; only a layout assertion or a profile catches this class. |

## Hint

`unsafe.Sizeof(shard{})` is 8. How many shards fit in the 64 bytes two cores are fighting over?

## Validate

```bash
make verify
```
