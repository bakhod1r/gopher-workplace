# The Block Profile Reports More Cycles Than The Machine Has

## Intuition

A sampled record stands for `rate` real events. That is one multiplication, and the same one for every quantity the record carries. Applying it twice to a single column inflates that column quadratically: at a rate of 100 the cycles come back 100 times too large, and at 1000 they come back 1000 times too large, while the neighbouring column stays right.

## Approach

1. Scale each sampled quantity by the rate once.

## Solution

```go
s.Cycles = r.Cycles * rate
```

## Walkthrough

The buggy line reads as though it is converting two things at once — as if cycles needed both the sampling factor and some second conversion — and the surrounding lines are correct, so nothing looks out of place. Every unit test written at a rate of one passes, because one squared is one. `TestScaleAppliesTheRateOnce` uses a rate of 100, and `TestScaleKeepsCyclesInStepWithNanos` catches it without knowing the expected value at all: two equal sampled quantities must stay equal after scaling.

## Pitfalls

- Scaling at collection and again at merge, which is this bug spread across two functions where neither looks wrong on its own.
- Forgetting to scale the count while scaling the time, which leaves a plausible total over an impossible average.
- Dividing by the rate instead of multiplying — the sampled value is the small one.
