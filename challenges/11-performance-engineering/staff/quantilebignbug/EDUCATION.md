# Every Quantile Collapses To The First Bucket Once The Fleet Merge Lands

## Intuition

`int64(q*1000) * total / 1000` avoids floating point by scaling the quantile into an integer first. That is a reasonable instinct, and it works for every total below about 9.2e15. Above that the multiplication overflows, the product wraps negative, the division carries the sign, and the clamp `target < 1` pulls the result to 1 — which is the first bucket, for every q.

## Approach

1. Compute the rank in `float64`, where the product cannot overflow.
2. Convert back to `int64` once, after the multiplication.

## Solution

```go
target := int64(q * float64(total))
```

A `float64` holds every integer up to 2^53 exactly, and above that the rounding error is a handful of observations out of quadrillions — far inside one bucket. The existing clamps then keep `target` in `[1, total]`.

## Walkthrough

The buggy expression is never wrong on the data anyone tests with: ten buckets of ten observations gives the same answer either way, and so does any single-process histogram. The failure needs a total large enough to overflow, which only a long-running fleet-wide merge produces. `TestQuantileAtFleetScaleTotals` pins it directly at 2e17, and `TestQuantileMatchesScaledTotals` pins the invariant that was actually violated: multiplying every count by a constant must not move the quantile.

## Pitfalls

- Reordering as `total / 1000 * int64(q*1000)`, which no longer overflows but quantises the rank to steps of 1000 — wrong in the other direction for small totals.
- Assuming `uint64` fixes it; it moves the ceiling by one bit and still wraps, silently and without the sign change that at least makes this one visible.
- Rounding the rank down to 0 and reading `buckets[0]` unconditionally — the clamp to at least 1 is what makes q=0 mean the first observation.
