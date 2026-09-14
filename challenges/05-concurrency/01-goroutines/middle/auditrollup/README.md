# Audit Roll-Up

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

The compliance job rolls a day of audit events into a histogram of outcomes. Classification is CPU-bound and the log is long, so the work is split into shards — one goroutine per shard. A single shared map guarded by a mutex would put every event through one lock; instead each shard tallies privately and the maps are merged once at the end.

## Task

Implement the exported function(s) in [auditrollup.go](auditrollup.go) so that:

1. Split `events` into `shards` contiguous chunks (`shards <= 0` means one; more shards than events means one event per shard).
2. Give each shard its own goroutine and its own local `map[string]int`.
3. Park each local map in `partials[s]` — a per-index slot, so no lock is needed.
4. After `wg.Wait()`, merge the partials into the result sequentially.
5. Return an empty non-nil map when there are no events, and classify each event exactly once.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RollUp([]string{"login", "denied", "logout"}, 2, classify)
Output: map[denied:1 ok:2]
```

**Example 2:**

```
Input:  RollUp([]string{"denied"}, 8, classify)
Output: map[denied:1]
```

**Example 3:**

```
Input:  RollUp(nil, 4, classify)
Output: map[]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Shard-local accumulation** | Per-goroutine state removes contention; the merge is O(buckets), not O(events). |
| 2 | **Chunking a slice** | `events[lo:hi]` shares the backing array — that is fine, because no shard writes to it. |
| 3 | **Maps and goroutines** | Concurrent writes to one map crash the runtime; a map per goroutine never does. |
| 4 | **`sync.WaitGroup`** | Merging before `Wait` reads maps that are still being filled. |

## Hint

Compute the chunk size as `(len(events)+shards-1)/shards` so the last shard takes the remainder — then clamp `shards` to `len(events)` and the empty-chunk case disappears.

## Validate

```bash
make verify
```
