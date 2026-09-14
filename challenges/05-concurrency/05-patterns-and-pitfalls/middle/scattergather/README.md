# Federated Search Scatter-Gather

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

The search index is split across shards, and a user query has to hit all of them. Scatter-gather is the pattern: one goroutine per shard, then a merge step that presents the union as a single ranked list. A shard that is down must fail the query rather than quietly return a result set with a slice of the corpus missing — users notice missing results long after the alert would have fired.

## Task

Implement the stubbed function in [scattergather.go](scattergather.go) so that:

1. Query every shard concurrently — one goroutine per shard.
2. Gather the hits and return them merged and sorted.
3. On the first shard error, cancel the remaining shards and return that error with a nil slice.
4. Return `ctx.Err()` with a nil slice when the caller's context is already finished.
5. Return an empty (non-nil) slice when there are no shards, or when no shard has hits.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SearchIndex(live ctx, "go", ["s2" "s1"], search)
Output: ["s1/go/1" "s1/go/2" "s2/go/1" "s2/go/2"], nil
```

**Example 2:**

```
Input:  SearchIndex(live ctx, "go", ["s1" "bad-s2"], search)
Output: nil, errShard
```

**Example 3:**

```
Input:  SearchIndex(cancelled ctx, "go", ["s1"], search)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Scatter-gather | Fan out one request per partition, then merge — the shape behind every federated query. |
| 2 | Per-shard result slots | `perShard[i]` is written by one goroutine, so the gather step needs no lock at all. |
| 3 | Fail-fast on partial data | A missing shard changes the answer, so the correct policy is cancel-and-error, not best-effort. |
| 4 | Deterministic merge | Sorting the union makes the response independent of which shard was fastest. |

## Hint

`perShard := make([][]string, len(shards))`, then flatten after `wg.Wait()` and `sort.Strings` the result.

## Validate

```bash
make verify
```
