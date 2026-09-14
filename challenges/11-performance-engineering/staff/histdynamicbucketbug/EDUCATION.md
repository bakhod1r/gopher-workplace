# Widening The Histogram Teleports The Slow Requests

## Intuition

The overflow counter is not a counter that happens to sit last. It is defined by its position: "everything above the top bound". Appending a new bound moves the top bound, so the slot that held overflow is now a bounded bucket, and the count it holds has silently been reattributed to a range of values it never belonged to.

## Approach

1. Read the overflow counter before the array changes shape.
2. Zero the slot it occupied — that slot is a bounded bucket now, and it starts empty.
3. Append the saved value as the new last element, which is the new overflow position.

## Solution

```go
for h.bounds[len(h.bounds)-1] < v {
	h.bounds = append(h.bounds, h.bounds[len(h.bounds)-1]*2)
	over := h.counts[len(h.counts)-1]
	h.counts[len(h.counts)-1] = 0
	h.counts = append(h.counts, over)
}
```

The three steps have to happen in that order inside the loop: each doubling shifts the overflow position by one, so carrying it once after the loop would leave it in whichever bucket the first iteration created.

## Walkthrough

`h.counts = append(h.counts, 0)` keeps the invariant everybody checks — one counter per bound plus one — and keeps `Total` exact, because no count is created or destroyed. Both of those are the reason the bug survives review. `TestWidenKeepsOverflowLast` pins the part that is actually wrong: after five observations above the top bound and one widening, `Overflow()` reads 0 and the count has surfaced in a bounded bucket, which `TestWidenLeavesNewBucketsEmpty` catches from the other side.

## Pitfalls

- Re-bucketing the overflow count into the new bounds. The individual values were never recorded, only counted, so there is no information left to place them with; they stay in overflow.
- Rebuilding `counts` with `make` and forgetting to copy, which keeps the shape and loses every count.
- Widening inside `Observe`. Then the overflow counter is never used, the bug is invisible in testing, and the histogram's memory is driven by whatever the largest observed value happened to be.
