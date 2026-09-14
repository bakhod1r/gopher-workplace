# The Mean Of The Means

## Intuition

A mean is a sum divided by a count. To combine means you have to reconstruct the sums, and that needs each group's count.

## Approach

1. Accumulate `mean * count` and the total count.

## Solution

```go
sum += g.Mean * float64(g.Count)
total += g.Count
```

## Walkthrough

With one 100ms request and 999 at 1ms, the correct overall mean is 1.099ms. The bug reports 50.5ms — a number no user has ever experienced, sitting on the dashboard that decides where the team spends next quarter.

## Pitfalls

- Averaging pre-aggregated metrics without their counts, in any rollup.
- Testing a weighted mean with equal-sized groups, where both formulas agree.
- Averaging percentiles across instances, which is not fixable by weighting at all — percentiles do not combine.
