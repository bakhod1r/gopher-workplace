# A p50 That Is Really A p75

## Intuition

Rank 2 of four samples is the second one, which lives at index 1. Using the rank directly reads one sample too far into the tail.

## Approach

1. Subtract one when converting the rank to an index.

## Solution

```go
idx := int(math.Ceil(p/100*float64(len(s)))) - 1
```

## Walkthrough

For `[1 2 3 4]` at p50 the rank is 2 and the buggy index is 2, returning 3 — the p75 value. At p100 the rank is 4, the index would be 4, and the clamp pulls it back to the last element, which happens to be correct: the one place everybody checks.

## Pitfalls

- Clamping after an off-by-one, which repairs the extremes and leaves the middle wrong.
- Mixing rank-based and index-based percentile definitions in one codebase.
- Comparing a shifted percentile against another system's and concluding your service is slower.
