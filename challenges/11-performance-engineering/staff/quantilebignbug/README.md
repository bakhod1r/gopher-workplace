# Every Quantile Collapses To The First Bucket Once The Fleet Merge Lands

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Per-process latency histograms read correctly. The fleet-wide roll-up, which sums weeks of counters across thousands of processes, reports p50, p90 and p99 all equal to the smallest bucket bound. Nothing about the distribution changed — only the magnitude of the counts did, and the rank the query is looking for is computed by multiplying that total before dividing it.

## Task

Fix the single planted bug in [quantilebignbug.go](quantilebignbug.go):

1. Find and fix the one bug so the target rank stays exact for totals in the tens of quadrillions.
2. The quantile of a distribution must not change when every count is scaled by the same factor.
3. The clamps and the bucket scan below the markers must keep working; the query must stay allocation-free.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Quantile([{1 10} {2 10}], 0.5)
Output: 1
```

**Example 2:**

```
Input:  10 buckets of 10, q=0.95
Output: 10
```

**Example 3:**

```
Input:  10 buckets of 2e16, q=0.9
Output: 9
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **int64 overflow** | `int64` wraps silently at 9.22e18; a total of 2e17 scaled by 900 is well past it. |
| 2 | **Multiply-then-divide** | Scaling by `k/1000` as `x*k/1000` keeps precision but needs headroom `x` may not have. |
| 3 | **float64 for ranks** | 53 bits of mantissa hold every rank a counter can reach; the conversion back to `int64` is exact enough for a bucket index. |

## Hint

Work out the intermediate value of the rank expression when the total is 2e17.

## Validate

```bash
make verify
```
