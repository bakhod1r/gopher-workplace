# The Merge That Forgets How Many

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

Each shard keeps its own quantile sketch and the aggregator merges them once a minute, because shipping raw samples was costing more bandwidth than the rest of the telemetry combined. The merged p99 reads far too low, and the effect is worst for the shards with the most traffic — the ones whose sketches have collapsed many samples onto few clusters.

## Task

Fix the single planted bug in [tdigestmergebug.go](tdigestmergebug.go):

1. Carry each merged centroid's sample count into the receiving digest.
2. `Count` after a merge must equal the sum of both digests' counts.
3. Merging two shard digests must give exactly the digest of the concatenated stream, at a hundred thousand samples.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a holds 10 three times, b holds 20 seven times; a.Merge(b); a.Count()
Output: 10
```

**Example 2:**

```
Input:  the same merge, a.Quantile(0.9)
Output: 20
```

**Example 3:**

```
Input:  50000 samples in each of two shards, merged; Quantile(0.99)
Output: the same value as a digest built from all 100000 samples
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Weighted sketches** | A centroid stands for many samples; its weight is the only record of how many. |
| 2 | **Mergeability** | A sketch is only mergeable if merge is equivalent to having seen the concatenated stream. |
| 3 | **Where the error hides** | Dropping weights barely moves the median and destroys the tail, which is the quantile you built the sketch for. |

## Hint

The digest already has a method that takes a count; look at what is being passed for it.

## Validate

```bash
make verify
```
