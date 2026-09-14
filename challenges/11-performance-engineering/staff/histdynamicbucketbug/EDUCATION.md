# The Histogram That Read Every Bound

## Intuition

The scan is not wrong, it is uninformed. It compares against bound 0, then bound 1, then bound 2, learning one bucket's worth of information per comparison. Because the bounds are ascending, a single comparison against the middle bound eliminates half the list. The two strategies always return the same index; they differ only in how many comparisons they need to get there, which is why no correctness test can tell them apart.

## Approach

1. Search for the lower bound: the smallest index `i` with `v <= bounds[i]`.
2. Keep a half-open window `[lo, hi)` over the bounds, starting at `[0, len(bounds))`.
3. On each step, compare against the midpoint; if `v` fits, the answer is at or below `mid`, otherwise it is above.
4. When the window is empty, `lo` is the answer — and it is `len(bounds)` exactly when no bound fits, which is the overflow bucket.

## Solution

```go
lo, hi := 0, len(h.bounds)
for lo < hi {
	h.Comparisons++
	mid := int(uint(lo+hi) >> 1)
	if v <= h.bounds[mid] {
		hi = mid
	} else {
		lo = mid + 1
	}
}
return lo
```

## Walkthrough

`TestLookupIsLogarithmicOnTailSamples` sends 100000 samples that all belong to bucket 1023 of a 1024-bucket histogram. The scan compares against bounds 0 through 1023 for every one of them: 102400000 comparisons against a budget of 1200000. The binary search needs 10 comparisons per sample — 1000000 in total — and passes.

`TestLookupIsLogarithmicOnSpreadSamples` spreads the samples evenly, which halves the scan's average to about 512 comparisons per sample; 51200000 still misses the budget by more than fortyfold.

Meanwhile `TestBucketEdges` walks -5, 10, 11, 20, 21, 30, 31 and 2^40 through a three-bound histogram and passes with the bug present, because both strategies place all eight identically. The regression is real and completely invisible in the output.

## Pitfalls

- Using `v < h.bounds[mid]` instead of `<=`: the bounds are inclusive upper bounds, so a sample exactly on a bound would slide into the next bucket and every edge test would move.
- Computing `mid` as `(lo + hi) / 2` and worrying about overflow: with slice indices it cannot overflow in Go, but `int(uint(lo+hi) >> 1)` is the habit worth keeping.
- Returning `hi` instead of `lo`: they are equal when the loop ends, but only `lo` is obviously the answer when `bounds` is empty and the loop never runs.
