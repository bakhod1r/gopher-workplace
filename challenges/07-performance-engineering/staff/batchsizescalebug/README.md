# The Batch Size That Does Not Scale

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The bulk writer is budgeted for at most 64 flushes per drain, however many records arrive: batches are supposed to grow with the input so the downstream system sees a bounded number of round trips. Small drains behave. A 100000-record backlog issues thousands of flushes and the downstream rate limiter starts rejecting.

## Task

Fix the single planted bug in [batchsizescalebug.go](batchsizescalebug.go):

1. Make `BatchSize` grow the batch with the input so a drain never exceeds `MaxFlushes` flushes.
2. Batches must never fall below `MinBatch`, and every record must still be written exactly once.
3. The flush count must stay bounded at n=100000 and beyond.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  BatchSize(100)
Output: 16   (the MinBatch floor)
```

**Example 2:**

```
Input:  BatchSize(1000000)
Output: 15625
```

**Example 3:**

```
Input:  NewWriter().Drain(100000 records)
Output: at most 64 flushes
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Work per unit of input** | A fixed batch size means flush count is O(n); a fixed flush budget means batch size is O(n). |
| 2 | **Ceiling division** | `(n + k - 1) / k` is how you cover n items in at most k batches. |
| 3 | **Instrumented counters** | Assert the number of flushes, not the wall clock of the drain. |

## Hint

Write out `BatchSize(1000000)` by hand with the expression as it stands and ask which side of the division the input belongs on.

## Validate

```bash
make verify
```
