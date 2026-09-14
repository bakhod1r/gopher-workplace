# The Hot Stacks Report Lists The Coldest Stacks

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The top-of-profile report is built by streaming every aggregated stack through a bounded heap, so a capture with millions of keys costs a handful of entries of memory. The memory bound holds. The report does not: it lists the stacks with the fewest samples, and the single hottest one only survives because it arrived first.

## Task

Fix the single planted bug in [topnheapbug.go](topnheapbug.go):

1. Find and fix the one bug so the heap discards the smallest candidate, not the largest.
2. The selection must keep holding at most n entries — memory stays O(n) in the report size, not in the stream length.
3. The output must stay ordered by count descending, ties broken by key ascending.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  TopN([{a,1} {b,9} {c,5} {d,2}], 2)
Output: [{b,9} {c,5}]
```

**Example 2:**

```
Input:  TopN([{z,4} {a,4} {m,1}], 2)
Output: [{a,4} {z,4}]
```

**Example 3:**

```
Input:  TopN([{a,3} {b,7}], 10)
Output: [{b,7} {a,3}]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Heap polarity** | `container/heap` puts the `Less`-smallest at index 0; top-N by count therefore needs a min-heap. |
| 2 | **The root is the eviction candidate** | The comparison against `h[0]` only means "better than the worst kept" if the root is the worst. |
| 3 | **Streaming selection** | Keeping n candidates makes the pass O(len·log n) time and O(n) memory instead of sorting the stream. |

## Hint

Which entry does `heap.Fix` put at index 0, and which entry is the code at index 0 meant to be?

## Validate

```bash
make verify
```
