# The Striped Table With One Live Stripe

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The per-key request counters were sharded into sixteen independently locked stripes so that eight writer goroutines would stop queueing behind a single mutex. The counts are right and the table is race-free, but the contention profile is unchanged from the single-mutex version and the mutex wait time still dominates the writer path. Every key is landing in the same place.

## Task

Fix the single planted bug in [stripedhashbug.go](stripedhashbug.go):

1. Make the stripe index actually depend on the key's hash.
2. The index must stay stable for a given key and stay inside the stripe range, including for a one-stripe table.
3. A hundred thousand distinct keys must spread across all sixteen stripes.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  c := New(8); c.Add("a", 2); c.Add("a", 3); c.Get("a")
Output: 5
```

**Example 2:**

```
Input:  New(16), 1000 distinct keys, count of stripes touched
Output: 16
```

**Example 3:**

```
Input:  New(16), 100000 distinct keys, c.Load()
Output: sixteen roughly equal counts, none zero
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock striping** | Independent shards only help if the keys reach more than one shard. |
| 2 | **Hash width** | A 32-bit hash carried in a `uint64` has nothing above bit 31; shifting it right by 32 yields zero, every time. |
| 3 | **Observing the distribution** | Assert the load per stripe, not just the total — the total is right either way. |

## Hint

Look at which bits of the hash the index is actually reading.

## Validate

```bash
make verify
```
