# Shard Aggregator

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

Scanner workers report partial row counts per shard, and the aggregator merges them into one map. There is a mutex, the map is only written under it, and code review passed. In production the merged totals come out low — never by much, never by the same amount, and only when more than one scanner runs.

The code in [shardaggregator.go](shardaggregator.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `AggregateShards` so that:

1. Every report contributes to exactly one shard total.
2. The merge is exact for 200,000 reports over 8 shards with 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race, and no `concurrent map read and map write` throw.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
AggregateShards([]Report{{"eu", 2}, {"eu", 3}}, 2) => map[eu:5]
```

**Example 2:**

```
AggregateShards(nil, 4)                            => map[]
```

**Example 3:**

```
AggregateShards([]Report{{"us", 1}}, 0)            => map[]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A mutex protects a critical *section*, not a variable** | Every access to the shared state — reads included — must be inside the same lock, or the lock guarantees nothing. |
| 2 | **Read-modify-write must be one section** | Reading the old total outside the lock and writing inside it is still lost-update territory: two workers read the same value and one overwrites the other. |
| 3 | **Maps are not goroutine-safe at all** | The runtime detects concurrent map access and throws `concurrent map read and map write`, an unrecoverable crash — not a wrong answer. |
| 4 | **`-race` and happens-before** | The detector flags the unsynchronised read directly, with both stacks, long before the totals look suspicious. |

## Hint

Draw the boundary of the critical section by hand: which of these three operations — read old, add, store new — are inside it?

## Validate

```bash
make verify
go test -race ./...
```
