# Requests Exactly On A Bucket Edge Land In The Wrong Bucket

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A service with a 10ms timeout produces a pile of requests that take exactly 10ms. The histogram files every one of them above the 10ms bucket, so the dashboard says the SLO is being missed by requests that in fact met it exactly. Only values sitting precisely on an edge are affected — which, with a timeout involved, is most of the interesting ones.

## Task

Fix the single planted bug in [histbucketedgebug.go](histbucketedgebug.go):

1. Find and fix the one bug so a value equal to a bucket's upper edge counts in that bucket.
2. Values above the last edge must still land in the overflow bucket.
3. The result must stay `len(bounds)+1` counts long.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Bucketize([1 10 11], [10])
Output: [2 1]
```

**Example 2:**

```
Input:  Bucketize([1 5 10 50 100 101], [10 100])
Output: [3 2 1]
```

**Example 3:**

```
Input:  Bucketize([200 300], [10 100])
Output: [0 0 2]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State the interval convention** | `(prev, b]` and `[prev, b)` are both fine; silently mixing them is not. |
| 2 | **Edges are where the mass is** | Timeouts, batch sizes and page sizes cluster exactly on boundaries. |
| 3 | **Overflow bucket** | The default index must remain `len(bounds)` so nothing is lost. |

## Hint

One comparison operator decides which side of the edge a value falls on.

## Validate

```bash
make verify
```
