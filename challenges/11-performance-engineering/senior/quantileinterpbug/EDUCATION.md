# The Interpolated Quantile Leans The Wrong Way

## Intuition

`frac` is how far past `sorted[lo]` the target position sits. The blend must therefore add `frac` of the gap. Using `1-frac` adds the part of the gap not yet travelled, mirroring the answer around the midpoint of the two neighbours.

## Approach

1. Weight the gap by `frac`, not its complement.

## Solution

```go
return sorted[lo] + frac*(sorted[hi]-sorted[lo])
```

## Walkthrough

For `[0 10]` at `q == 0.25`, `pos` is 0.25, `lo` is 0, `hi` is 1, `frac` is 0.25. The correct value is `0 + 0.25*10 == 2.5`. The bug computes `0 + 0.75*10 == 7.5`. When `frac` is 0 — every position landing exactly on a sample — the bug returns `sorted[lo] + (sorted[hi]-sorted[lo]) == sorted[hi]`, which happens to equal `sorted[lo]` there because `lo == hi`. That coincidence is what lets the bug survive the exact-rank tests.

## Pitfalls

- Computing `hi` as `lo+1` without clamping, which reads past the end at `q == 1`.
- Mixing this definition with nearest-rank elsewhere in the same dashboard.
- Interpolating over a pre-bucketed histogram as though the bucket held a uniform distribution — the error there is the bucket width, not the arithmetic.
