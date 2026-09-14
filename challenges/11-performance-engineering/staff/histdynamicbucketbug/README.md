# Widening The Histogram Teleports The Slow Requests

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The latency histogram starts narrow and is widened when the service takes on a slower workload. Every time it widens, the dashboard redraws with a spike of traffic in a bucket that never received any: the requests that had been counted above the top bound reappear as if they had been fast. Nothing was lost — the total is right — but the values moved.

## Task

Fix the single planted bug in [histdynamicbucketbug.go](histdynamicbucketbug.go):

1. Find and fix the one bug so widening leaves every counter in its own bucket.
2. `len(counts)` must stay `len(bounds)+1`, with the overflow counter last.
3. The total across all buckets must not change when the histogram is widened, and new bounds must start empty.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  h := New(4); Observe(100) x5; Widen(64)
Output: Overflow() == 5, Count(0..3) == 0
```

**Example 2:**

```
Input:  h := New(4); Widen(16); Observe(1); Observe(5); Observe(9)
Output: Count(0) == 1, Count(1) == 1, Count(2) == 1
```

**Example 3:**

```
Input:  h := New(1); Widen(1<<30)
Output: about 30 bounds, Total() == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Positional counters** | A count means nothing without its index; resizing the array re-indexes every counter after the insertion point. |
| 2 | **The overflow bucket** | "Above everything" is a position relative to the top bound, so it has to move when the top bound moves. |
| 3 | **Resize invariants** | `len(counts) == len(bounds)+1` is the contract; check it after every structural change, not only at construction. |

## Hint

`append` puts the new counter at the end. What was already there?

## Validate

```bash
make verify
```
