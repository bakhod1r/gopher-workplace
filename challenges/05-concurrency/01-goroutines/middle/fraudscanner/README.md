# Fraud Scanner

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

Every card batch is scored by a fraud model before it is submitted. Scoring is CPU-bound, so the batch is cut into shards and scored in parallel. The flagged transactions go to a human reviewer who reads them against the original batch listing — so they must come back in batch order, not in shard-completion order.

## Task

Implement the exported function(s) in [fraudscanner.go](fraudscanner.go) so that:

1. Split `amounts` into `shards` contiguous chunks (`shards <= 0` means one; never more shards than amounts).
2. Score each chunk in its own goroutine, joined with a `sync.WaitGroup`.
3. Collect that chunk's flagged amounts into a **local** slice, then park it in `parts[s]`.
4. After `Wait`, concatenate `parts` in shard order — which is exactly batch order, because the chunks were contiguous.
5. Return an empty non-nil slice when nothing is flagged or there is nothing to scan.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  FlagSuspicious([]int{900, 10, 800, 20, 700}, 2, score)
Output: [900 800 700]
```

**Example 2:**

```
Input:  FlagSuspicious([]int{10, 20}, 2, score)
Output: []
```

**Example 3:**

```
Input:  FlagSuspicious(nil, 4, score)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Partitioned ownership** | Contiguous chunks plus in-order concatenation reproduce input order with zero coordination. |
| 2 | **Local accumulation** | Appending to a goroutine-local slice needs no lock; only the parked result is shared. |
| 3 | **Chunk arithmetic** | Round the chunk size up, clamp the last `hi` — off-by-one here silently drops transactions. |
| 4 | **`sync.WaitGroup`** | Concatenating before `Wait` reads `parts` entries that are still nil. |

## Hint

Ordering is a property of the *decomposition*, not of the synchronisation: because shard `s` holds a contiguous window and you append the shards in order, the sort you would otherwise need disappears.

## Validate

```bash
make verify
```
