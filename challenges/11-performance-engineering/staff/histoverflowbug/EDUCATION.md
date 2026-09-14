# The Heap Report Says Four Gigabytes No Matter How Big The Heap Gets

## Intuition

Two things exceed 32 bits here, and only one of them is obvious. `c * h.sizes[i]` is a product of two `uint32` values, so it is computed in 32 bits — two million objects of four kilobytes wraps inside a single bucket. The running total wraps as well, even when no bucket does. Widening the result type at the `return` fixes neither; by then the value has already wrapped.

## Approach

1. Declare the accumulator `uint64` — it has to hold the sum, not an element.
2. Convert both factors to `uint64` before multiplying, so the product is computed at the wider width.

## Solution

```go
var total uint64
for i, c := range h.counts {
	total += uint64(c) * uint64(h.sizes[i])
}
return total
```

## Walkthrough

The signature already returns `uint64` and the function ends with a conversion to it, which reads as if the width had been handled. The stored types match the capture format, so nothing looks out of place. Every test written against kilobyte-scale fixtures passes. `TestTotalBytesBeyondFourGigabytes` pins the per-bucket product and `TestTotalBytesAccumulatesAcrossManySmallBuckets` pins the accumulator separately, because fixing only one of the two still leaves the other wrapping.

## Pitfalls

- `return uint64(total)` after accumulating narrow, which is where this bug came from: the conversion is applied to a value that already wrapped.
- `uint64(c * h.sizes[i])`, which converts the product rather than the factors and computes exactly the same wrapped number.
- Reaching for `float64` to get range. It buys 53 bits of exact integers and then starts rounding silently, which is harder to notice than wrapping.
