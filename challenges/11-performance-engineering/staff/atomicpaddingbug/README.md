# The Sharded Counter With One Hot Shard

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The event counter was sharded and padded to a cache line each so that eight ingest goroutines could increment without fighting over one atomic word. The totals are exact and the padding is there, but the counter scales no better than a single `atomic.Int64` did, and the CPU profile shows every writer parked on the same address.

## Task

Fix the single planted bug in [atomicpaddingbug.go](atomicpaddingbug.go):

1. Compute the shard mask so that a power-of-two shard count maps ids across the whole array.
2. `ShardOf` must stay in range for every id, and `Total` must stay exact.
3. A large id space must occupy every shard, not one.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewCounter(5).Shards()
Output: 8
```

**Example 2:**

```
Input:  c := NewCounter(16); c.Inc(i) for i in 0..100000; c.Occupied()
Output: 16
```

**Example 3:**

```
Input:  8 goroutines each incrementing 20000 distinct ids; c.Total()
Output: 160000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Power-of-two masking** | For a size that is a power of two, the mask is `size-1`; `size & (size-1)` is the zero test. |
| 2 | **False sharing** | Padding to a cache line only pays off if writers actually land on different lines. |
| 3 | **Asserting contention** | You cannot assert "it was slow"; assert the observable distribution across shards. |

## Hint

The padding is doing its job. Look at the arithmetic that decides which padded slot a writer reaches.

## Validate

```bash
make verify
```
