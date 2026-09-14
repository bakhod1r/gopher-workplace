# The Mutex Profile That Half-Scales

## Intuition

A 1-in-N profiler does not record a sample of the counts and the full durations; it records nothing at all for the events it skips. Each surviving record therefore carries roughly 1/N of the events *and* 1/N of the cycles those events blocked for. Recovering the population estimate means multiplying both by N.

Multiplying only the count produces a summary whose two halves live on different scales. Every ratio derived from them is then wrong by a factor of N, and — the giveaway — changes whenever the rate is retuned.

## Approach

1. Note that `Contentions` is already scaled by `r`.
2. Apply the same factor to the cycles as they are accumulated.

## Solution

```go
s.Cycles += rec.Cycles * r
```

## Walkthrough

`TestSampledProfileScalesCycles` aggregates the single record `{a, 10, 500}` at rate 100. The count becomes 1000, so the fixed cycles must become 50000 and `BlockedNanos` 25000. With the bug they stay at 500 and 250. `TestAverageIsRateIndependent` makes the error unmissable: the same 6.4 million contentions at 50 cycles each yields an average of 50 at rate 1, 10 at rate 5, and 0 at rate 100 — the ratio collapses by exactly the factor that was not applied. After the fix all four rates report 50, and at scale the rate-1000 totals match the unsampled totals cycle for cycle.

## Pitfalls

- Dividing `Contentions` by the rate instead of multiplying `Cycles` by it: the ratio becomes rate-independent again, but both totals are now 1/N of the truth, and `TestTotalsAreRateIndependentAtScale` catches it.
- Scaling inside `AvgCyclesPerContention` rather than in `Aggregate`: `Summary.Cycles` and `BlockedNanos` stay wrong for every other consumer of the summary.
- Treating cycles as nanoseconds and dropping `CyclesPerNanosecond`: that is a second, unrelated error, and it does not cancel the missing rate factor.
