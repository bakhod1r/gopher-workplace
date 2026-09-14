# The Trimmed Mean Is Trimming Asymmetrically

## Intuition

Go slice bounds are half-open, so `sorted[lo:n-lo]` already excludes exactly `lo` elements at the top. Subtracting a further one treats the bound as inclusive and removes one extra sample from the slow tail.

## Approach

1. The upper bound is `n - lo`, nothing more.

## Solution

```go
hi := n - lo
```

## Walkthrough

With ten samples at 10%, `lo` is 1. The correct bound is `sorted[1:9]`, eight samples, one gone from each end. The bug computes `sorted[1:8]`, dropping 9 and 10 while dropping only 1 — a mean pulled downward by the missing slow sample. At `pct == 0` the asymmetry is undeniable: `lo` is 0, so nothing should go, yet `hi` is `n-1` and the largest sample vanishes.

## Pitfalls

- Rounding the trim count up on one end and down on the other.
- Trimming by value threshold rather than by count, which removes a variable number of samples per run.
- Trimming in place on the caller's slice, so later readers see a truncated sample set.
