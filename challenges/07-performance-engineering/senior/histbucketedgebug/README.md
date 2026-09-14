# Half The Samples In The Wrong Bucket

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

The latency histogram is shifted: everything looks half a bucket slower than the raw samples say, and values in the upper half of each bucket have moved up one. The bucket index is being rounded to the nearest bucket instead of truncated into the one the value falls in.

## Task

Fix the single planted bug in [histbucketedgebug.go](histbucketedgebug.go):

1. Find and fix the one bug so a value lands in the bucket containing it.
2. Buckets are half-open: 9.99 belongs to `[0,10)` and 10 to `[10,20)`.
3. Negative samples must still be dropped and the overflow bucket must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Histogram([5 6 9], 10, 2)
Output: [3 0 0]
```

**Example 2:**

```
Input:  Histogram([0 9.99 10 19.99 20 29.99 30 1000], 10, 3)
Output: [2 2 2 2]
```

**Example 3:**

```
Input:  Histogram([0 5 15], 10, 1)
Output: [2 1]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Bucketing truncates** | The index is `floor(v/width)`; rounding shifts every bucket by half its width. |
| 2 | **Half-open boundaries** | `[a, b)` — the lower edge belongs to the bucket, the upper edge does not. |
| 3 | **A shifted histogram still looks plausible** | The shape survives; only the labels are wrong. |

## Hint

Why is there a `+ 0.5` in the index calculation?

## Validate

```bash
make verify
```
