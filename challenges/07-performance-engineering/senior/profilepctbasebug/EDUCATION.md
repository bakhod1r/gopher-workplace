# Percentages That Sum To 400%

## Intuition

"What share of the profile is this" divides by everything. Dividing by the largest entry answers a different question — "how does this compare to the worst offender" — and produces a column that cannot be read as percentages.

## Approach

1. Accumulate the sum instead of the maximum.

## Solution

```go
basis += v
```

## Walkthrough

For `{a:3, b:1}` the buggy basis is 3, so `a` reports 100% and `b` reports 33%, summing to 133%. Ten equal functions each report 100%, for a total of 1000% — and with a single-function profile the bug is invisible.

## Pitfalls

- Any denominator that is not the total when the column is labelled with a percent sign.
- Testing percentage code with one-row inputs, where max and sum coincide.
- Publishing a column that sums past 100 without noticing.
