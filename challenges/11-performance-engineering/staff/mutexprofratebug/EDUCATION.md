# Contention Disappeared The Day Sampling Was Turned Down

## Intuition

`runtime.SetMutexProfileFraction(rate)` means the runtime keeps one contention event in `rate`. The capture has already been divided by `rate`; the report's job is to undo that. Dividing a second time applies the sampling twice, so at rate 100 the numbers come back ten thousand times smaller than reality — and anything reported as a one or a two is floored to zero and drops out of the report entirely.

## Approach

1. Treat `rate` as the denominator of the sampling fraction, so each reported event stands for `rate` events.
2. Multiply both the contention count and the delay by it, writing into the new slice.

## Solution

```go
out[i] = Record{
	Stack:       r.Stack,
	Contentions: r.Contentions * int64(rate),
	DelayNanos:  r.DelayNanos * int64(rate),
}
```

Rate 1 then falls out as the identity, which is what "report everything" has to mean.

## Walkthrough

In staging the fraction is 1, and at rate 1 multiplying and dividing are the same operation, so the function is exercised the whole way through development without the direction ever mattering. It also looks reasonable in isolation: there is a rate, the values are scaled by it, and the scaled report is smaller than the raw capture — which is what you would expect if you believed the capture was the total. `TestScaleSampledCapture` and `TestScaleSmallCountsSurviveAHighRate` are the two that separate the directions, the second because a stack reported once is exactly where integer division erases a whole call site.

## Pitfalls

- Reading the fraction as a probability in the other direction, `1/rate` of events *missed* rather than kept.
- Scaling with floats and rounding to int, which introduces a bias at every row for no benefit — the estimate is a whole number of events by construction.
- Treating rate 0 as "no scaling needed". It means profiling was off, so the capture is empty rather than complete; dividing by it panics and multiplying by it zeroes everything.
