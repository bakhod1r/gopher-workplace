# The Running Median Reports Zero For Odd-Length Streams

## Intuition

The two-heap median works because of an asymmetry: for an odd count, one half has to be bigger, and the design puts the extra sample on `low` so the median is `low`'s top. A rebalance that fires as soon as `low` exceeds `high` refuses to let that extra sample exist, so every odd count ends up with `low` one short and the median read comes off an empty heap.

## Approach

1. Treat `low` as over-full only when it exceeds `high` by more than one.
2. Leave the other direction alone: `high` may never exceed `low` at all.

## Solution

```go
if s.low.Len() > s.high.Len()+1 {
	heap.Push(&s.high, heap.Pop(&s.low))
} else if s.high.Len() > s.low.Len() {
	heap.Push(&s.low, heap.Pop(&s.high))
}
```

The two conditions are deliberately not symmetric: the allowed states are `len(low) == len(high)` and `len(low) == len(high)+1`, which is exactly `ceil(n/2)` on the left.

## Walkthrough

The buggy condition keeps the heaps looking tidy — perfectly equal after every push — and even-length streams come out right, so half the median tests pass. The samples are all still there, the structure is still O(log n), and nothing panics. `TestHalvesKeepTheBalanceInvariant` pins the invariant directly at every length from 1 to 20; `TestMedianOfOneSample` shows what the panel saw first.

## Pitfalls

- Making both conditions symmetric with `+1`, which allows `high` to run one ahead and leaves the median on the wrong side for odd counts.
- Rebalancing before routing the new sample, so a value that belongs in `high` is pushed onto `low` and the heap tops no longer bracket the median.
- Recomputing the median by merging and sorting both heaps per query. It is correct, and it makes an O(n log n) stream O(n² log n).
