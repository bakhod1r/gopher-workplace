# A Merge Without a Happens-Before Edge

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

A row-count report fans out over every shard and merges the per-shard maps into one total. There is a mutex, it is taken on every iteration, and the totals are right whenever the report runs against a handful of shards. In production, against two thousand, the process dies with `concurrent map writes` — or worse, quietly returns totals that are too low.

The code in [shardaggregate.go](shardaggregate.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Aggregate` so that:

1. Every shard's counts are merged into the total exactly once.
2. The shared map is only touched while the merge lock is held.
3. The result is independent of how many workers run.
4. Zero shards return an empty map without starting workers.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Aggregate(2_000, 8, rows)
Output: every key totalling 2_000
```

**Example 2:**

```
Input:  Aggregate(64, 1, rows)
Output: the same totals, one worker at a time
```

_Explanation:_ correct even where the bug cannot show.

**Example 3:**

```
Input:  Aggregate(0, 4, rows)
Output: an empty map
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Happens-before on shared state** | Two goroutines touching one map need a synchronising edge between them, not merely correct arithmetic. |
| 2 | **Map internals** | A Go map is not atomic and not race-tolerant: concurrent writes are detected and fatal. |
| 3 | **Lock scope** | The critical section must cover the whole read-modify-write, not just the write. |

## Hint

The lock is taken on every iteration. Ask which state it is actually protecting, and which state two workers share.

## Validate

```bash
make verify
go test -race ./...
```
