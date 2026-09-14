# The Profile Merge That Loses Samples

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The continuous-profiling collector merges the per-minute profiles from every instance into one fleet-wide view. The merged totals have been quietly low for months: the fleet appears to spend less CPU than any single instance reports, and the hottest stacks — the ones that appear in every instance's profile — are the most understated of all.

## Task

Fix the single planted bug in [mergesamplescalebug.go](mergesamplescalebug.go):

1. Find and fix the one bug so a stack present in both profiles carries the samples of both.
2. `Merge` must leave its inputs untouched.
3. The merged total must equal the sum of the two inputs' totals, at any scale and any amount of overlap.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a = {x:3}, b = {y:4}; Merge(a, b).Total()
Output: 7
```

**Example 2:**

```
Input:  a = {main;work:3}, b = {main;work:4}; merged["main;work"]
Output: 7
```

**Example 3:**

```
Input:  MergeAll([{a:1,b:2}, {a:10}, {a:100,b:5}]); merged["a"], Total()
Output: 111, 118
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`=` versus `+=` on a map** | For a key already present these differ entirely, and for an absent key they are identical — which is why disjoint profiles look fine. |
| 2 | **Merging is a fold** | `MergeAll` applies the same step repeatedly, so a per-step loss compounds across the fleet. |
| 3 | **Conservation as an invariant** | The merged total must equal the sum of the inputs; that is the assertion to write, not a spot check. |
| 4 | **Overlap is the test** | The dial is 100000 additions over 1000 shared stacks: at that overlap, half the samples disappear. |

## Hint

Look at what happens to a stack the first loop has already written when the second loop reaches it.

## Validate

```bash
make verify
```
