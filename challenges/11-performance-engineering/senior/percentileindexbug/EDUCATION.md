# The p50 Is One Sample Too High

## Intuition

Nearest rank is defined on 1-based ranks: the p-th percentile is the sample at rank `ceil(p/100 · n)`. Slices are 0-based, so the index is one less. Truncating with `int(...)` does the opposite of the required rounding and then forgets the offset.

## Approach

1. Compute the rank with `math.Ceil(p / 100 * float64(n))`.
2. Subtract one to get the slice index; the existing clamps handle `p == 0`.

## Solution

```go
idx := int(math.Ceil(p/100*float64(len(sorted)))) - 1
```

## Walkthrough

For ten samples at p90 the rank is `ceil(9) == 9`, index 8, which is the value 9. With the bug the index is `int(9.0) == 9`, giving 10 — the maximum. At p50 over four samples the rank is 2, index 1, value 2; the bug yields index 2 and value 3. The clamp at the top of the range is what keeps this from panicking at p100 and thus from ever being noticed.

## Pitfalls

- Mixing nearest-rank and linear-interpolation definitions between services; both are defensible, disagreeing about which is in use is not.
- Forgetting that floating point makes `p/100*n` land just below an integer — compute the rank once and round deliberately.
- Sorting the caller's slice in place, which corrupts the sample buffer for every later reader.
