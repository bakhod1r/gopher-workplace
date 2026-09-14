# The Tail Of Every Batch

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

Writes are batched to cut syscalls, and the totals downstream are short by a little every time — never by a lot, never reproducibly in the load test, which sends a round number of events. Production does not send round numbers.

## Task

Fix the single planted bug in [batchflushlostbug.go](batchflushlostbug.go):

1. Find and fix the one bug so a trailing partial batch is flushed.
2. An input that divides evenly must still produce exactly `n/size` flushes — no empty final call.
3. An empty input must flush nothing.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  BatchSizes(4, 2)
Output: [2 2]
```

**Example 2:**

```
Input:  BatchSizes(5, 2)
Output: [2 2 1]
```

**Example 3:**

```
Input:  SumBatched([1 2 3 4 5 6 7], 3)
Output: 28
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Batching needs a drain step** | The loop only flushes on a boundary; the tail never reaches one. |
| 2 | **`== size` versus `> 0`** | After the loop the batch is either empty or short — never exactly full. |
| 3 | **Round numbers hide it** | Benchmarks with n divisible by the batch size pass with the bug in place. |

## Hint

After the loop, can `len(batch)` ever equal `size`?

## Validate

```bash
make verify
```
