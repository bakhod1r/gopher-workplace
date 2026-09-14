# The Fold That Rescanned Everything It Had Folded

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The flamegraph pipeline folds raw samples into one row per stack. It produces exactly the right rows in exactly the right order. It also takes four minutes on the profiles from the busiest service and under a second on everything else, and the difference is not the file size — it is the number of distinct stacks. The folder builds a key-to-row index that nothing reads.

## Task

Fix the single planted bug in [foldquadraticbug.go](foldquadraticbug.go):

1. Folding a sample must cost a bounded number of key comparisons, not one per accumulated row.
2. The rows, their order and the totals must not change.
3. Folding 20000 samples must stay under 80000 comparisons.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Add("a;b",10); Add("a;c",4); Add("a;b",5)
Output: [{a;b 15} {a;c 4}]
```

**Example 2:**

```
Input:  20000 distinct keys; Comparisons
Output: at most 80000
```

**Example 3:**

```
Input:  20000 samples over 4000 distinct keys; Total, Comparisons
Output: 20000, at most 80000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Linear scan versus hash lookup** | A scan per item over a growing result turns an O(n) pass into O(n^2). |
| 2 | **Index plus ordered slice** | Keeping a map alongside a slice gives O(1) lookup and stable insertion order at once. |
| 3 | **Instrumented counters** | Asserting an operation count is deterministic; asserting a duration is a flake waiting to happen. |

## Hint

The folder already knows where every key's row is. Nothing currently asks it.

## Validate

```bash
make verify
```
