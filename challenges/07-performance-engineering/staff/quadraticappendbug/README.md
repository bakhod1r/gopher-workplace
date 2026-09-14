# The Result Rebuilt Once Per Batch

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The ingest path concatenates per-shard batches of sample ids into one flat run
before handing it to the writer. It was written to size the result exactly, so
there is never any wasted capacity. Wall time on the concatenation step grows
with the square of the run length, and the copy instrumentation added last
sprint confirms it.

## Task

Fix the single planted bug in [quadraticappendbug.go](quadraticappendbug.go):

1. Build the result by growing one slice instead of rebuilding it per batch.
2. `Copied` must count only the elements actually moved.
3. The order and contents of the flattened run must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  (&Flattener{}).Flatten([][]int{{1, 2}, {3}, {}, {4, 5}})
Output: [1 2 3 4 5]
```

**Example 2:**

```
Input:  f := &Flattener{}; f.Flatten([][]int{{1,2,3},{4,5,6},{7,8,9}}); f.Copied
Output: 9
```

**Example 3:**

```
Input:  f.Flatten(10000 batches of 10), then f.Copied
Output: 100000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Amortised growth** | `append` doubles capacity, so total copying across a build is O(n), not O(n^2). |
| 2 | **Exact sizing is not free** | Resizing to the exact length on every step re-copies everything already collected. |
| 3 | **Counting work, not timing it** | A copy counter turns "it feels quadratic" into a deterministic assertion. |

## Hint

The elements already in `out` do not need to move when a new batch arrives.

## Validate

```bash
make verify
```
