# Two Histograms Merge Into Nonsense

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

One service records latency in 10ms buckets, another in 100ms buckets. Merging their histograms adds bucket 3 of one to bucket 3 of the other — 30ms of traffic combined with 300ms of traffic — and the merged p99 comes out an order of magnitude wrong. Meanwhile, merging two correctly matched histograms is being rejected outright just because one of them has seen a slower request and grown an extra bucket.

## Task

Fix the single planted bug in [histmergewidthbug.go](histmergewidthbug.go):

1. Find and fix the one bug so the guard rejects mismatched bucket **widths**, returning `ErrWidth`.
2. Histograms of the same width but different lengths must merge, with the shorter one zero-padded.
3. Neither input may be modified.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Merge({10 [1 2]}, {100 [3 4]})
Output: ErrWidth
```

**Example 2:**

```
Input:  Merge({10 [1 2]}, {10 [3]})
Output: {10 [4 2]}
```

**Example 3:**

```
Input:  Merge({5 [1 1]}, {5 [2 3]})
Output: {5 [3 4]}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What makes buckets comparable** | The layout — the width — not how many buckets happen to be populated. |
| 2 | **Guarding the wrong field** | A validation that checks something adjacent to the invariant is worse than none: it looks safe. |
| 3 | **Zero-padding** | A histogram that has seen no slow requests simply has fewer buckets; that is data, not an error. |

## Hint

The guard is comparing lengths. The contract is about widths.

## Validate

```bash
make verify
```
