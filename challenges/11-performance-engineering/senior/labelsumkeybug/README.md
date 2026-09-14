# Two Label Combinations Share One Row

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The per-label breakdown shows one combination carrying suspiciously much traffic, and one that the dashboard swears exists is missing entirely. The totals across the whole table are right. Only the split is wrong — some combinations are landing in the same bucket.

## Task

Fix the single planted bug in [labelsumkeybug.go](labelsumkeybug.go):

1. Find and fix the one bug so the group key separates label values with `|`.
2. Distinct combinations of label values must never share a bucket.
3. A missing label still contributes an empty value, and the output ordering must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  SumByLabels([{{region:eu} 2} {{region:eu} 3} {{region:us} 1}], [region])
Output: [{eu 5} {us 1}]
```

**Example 2:**

```
Input:  SumByLabels([{{a:ab b:c} 1} {{a:a b:bc} 2}], [a b])
Output: [{a|bc 2} {ab|c 1}]
```

**Example 3:**

```
Input:  SumByLabels([{{region:eu tier:free} 1} {{region:eu tier:paid} 4}], [region tier])
Output: [{eu|paid 4} {eu|free 1}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Composite keys need a separator** | Concatenating fields makes `ab`+`c` and `a`+`bc` the same key. |
| 2 | **Aggregation hides collisions** | The grand total stays correct while the breakdown silently merges rows. |
| 3 | **`strings.Builder`** | Building a key field by field is cheap; forgetting the delimiter is the cost. |

## Hint

Look at what is written between two label values — nothing is.

## Validate

```bash
make verify
```
