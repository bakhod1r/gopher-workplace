# The Hot Stacks Report Lists The Coldest Stacks

## Intuition

`container/heap` maintains the invariant that the `Less`-smallest element sits at index 0. A bounded top-N pass compares each arriving entry against the root and replaces it when the arrival is better, so the root has to be the *worst* entry currently kept. For "largest counts", that means a min-heap: `Less` ordered by ascending count.

## Approach

1. Decide which entry should be thrown away first — the smallest count.
2. Order `Less` so that entry is the `Less`-smallest, and the heap puts it at index 0.

## Solution

```go
func (h heapOf) Less(i, j int) bool {
	return h[i].Count < h[j].Count
}
```

The final sort is separate and already orders the surviving n descending, ties by key.

## Walkthrough

The buggy comparison reads like the answer: the report is ordered by count descending, so `>` looks like the ordering being asked for. It also leaves everything structurally sound — the heap invariant holds, the memory bound holds, and the loop's `e.Count > h[0].Count` guard is still a sensible-looking line. What changes is which entry sits at the root: with a max-heap, the root is the hottest stack, so the pass only ever replaces its best candidate and keeps the cold ones.

`TestTopNPicksTheLargest` pins it on four entries; `TestTopNOverAStream` shows the shape across a million ascending counts, where the result is the maximum plus the two entries that happened to arrive first. `TestTopNHoldsOnlyNEntries` is the ceiling that stops the fix from being "sort the stream and slice it": the allocation count must not depend on the stream length.

## Pitfalls

- Fixing the polarity by reversing the final sort instead, which reorders the wrong n entries.
- Pushing every entry and popping n at the end, which is correct and O(stream) memory — the bound is the point.
- Forgetting `heap.Fix` after writing `h[0]` directly, which leaves the root stale and quietly breaks the invariant.
