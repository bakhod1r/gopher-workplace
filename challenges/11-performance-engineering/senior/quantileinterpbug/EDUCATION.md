# An Interpolated Percentile That Leans High

## Intuition

Lay four samples on a line and there are three steps between them. A percentile is a walk along those steps, so the multiplier is `n-1`.

## Approach

1. Compute the position over `len(s)-1` gaps.

## Solution

```go
pos := float64(len(s)-1) * p / 100
```

## Walkthrough

For `[1 2 3 4]` at p50, the buggy position is `4 * 0.5 = 2`, landing exactly on sample 3 instead of blending 2 and 3 into 2.5. At p100 the position would be 4 — past the end — and the existing bound check quietly returns the last sample, hiding the error at the one point everyone verifies.

## Pitfalls

- Using `n` for the position and `n-1` for the bounds, so only the interior is wrong.
- Comparing interpolated percentiles against nearest-rank ones and calling the difference a bug in the other system.
- Fixing the ends with a special case instead of fixing the multiplier.
