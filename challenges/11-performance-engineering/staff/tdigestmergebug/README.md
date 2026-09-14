# The Merged Latency Sketch Forgets Most Of Its Samples

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Each shard keeps a bounded digest of its request latencies and the collector merges them into one. The merged digest reports a p50 near the top of the range and stands for a few dozen samples when the shards together saw millions. The centroid means look plausible; the weights behind them do not survive compression.

## Task

Fix the single planted bug in [tdigestmergebug.go](tdigestmergebug.go):

1. Find and fix the one bug so folding two centroids keeps the samples of both.
2. The digest must stay within its centroid bound however many digests are merged into it.
3. The folded centroid's mean must stay the weighted mean of the two sides.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  combine({10, 1}, {20, 3})
Output: {17.5, 4}
```

**Example 2:**

```
Input:  a with 1000 samples; b with 500 samples; a.Merge(b); a.TotalWeight()
Output: 1500
```

**Example 3:**

```
Input:  New(32); merge 2000 digests of 100 samples each; Len()
Output: at most 32
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Weight is the sample count** | A centroid stands for many samples; folding two of them must add their weights, not pick one. |
| 2 | **Weighted means** | The mean of a merged cluster is weighted by each side's count, so a lost weight skews every later fold. |
| 3 | **Bounded sketches** | Compression is what keeps a digest O(max) instead of O(samples) — and it runs on every merge. |

## Hint

Compare the weight that goes into the mean with the weight that comes out of the centroid.

## Validate

```bash
make verify
```
