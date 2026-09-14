# The Histogram That Read Every Bound

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The latency histogram was widened from 20 buckets to 1024 so the tail could be read at finer resolution. The exported numbers are still exactly right, and ingest CPU went up by more than an order of magnitude. The bounds have always been sorted; nothing in the lookup path takes advantage of that.

## Task

Fix the single planted bug in [histdynamicbucketbug.go](histdynamicbucketbug.go):

1. Locating a sample's bucket must cost O(log buckets) comparisons.
2. Every sample must still land in exactly the bucket it lands in today, edges included.
3. Ingesting 100000 samples over 1024 buckets must stay under 1200000 comparisons.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New([10,20,30]); Observe(10)
Output: bucket 0   (bounds are inclusive upper bounds)
```

**Example 2:**

```
Input:  New([10,20,30]); Observe(31)
Output: bucket 3   (the overflow bucket)
```

**Example 3:**

```
Input:  100000 samples in the top bucket of a 1024-bucket histogram; Comparisons
Output: at most 1200000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Binary search on sorted bounds** | Sorted input turns a linear membership scan into a logarithmic one. |
| 2 | **Lower-bound semantics** | You want the first index with `v <= bounds[i]`, and the loop must return `len(bounds)` when there is none. |
| 3 | **Invisible regressions** | Output-identical bugs are only caught by measuring work; correctness tests will never see them. |

## Hint

The bounds are ascending. The lookup treats them as if they were in no order at all.

## Validate

```bash
make verify
```
