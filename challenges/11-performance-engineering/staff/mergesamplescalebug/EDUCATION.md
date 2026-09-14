# The Merged Profile Blames Whichever Machine Was Sampled Fastest

## Intuition

A sample count answers "how many times did the timer fire in this stack", which is only comparable between captures that share a timer. The period is the conversion: one sample at 100 Hz stands for ten milliseconds of CPU, one sample at 1000 Hz for one. Adding the counts directly weights every capture by its own sampling rate, so the hosts profiled most aggressively appear to be doing most of the work.

## Approach

1. Convert each count to a duration using the period of the capture it came from.
2. Accumulate the durations, which are now in the same unit for every capture.

## Solution

```go
total[stack] += count * p.PeriodNanos
```

The conversion has to happen inside the per-profile loop — after the merge there is no way to tell which capture a value came from, and therefore no way to scale it.

## Walkthrough

Every capture in a single-rate fleet has the same period, so merging raw counts is off by one constant factor across the board and the ranking is right. The output is the shape everyone expects: the hot stacks are at the top, the numbers grow with load. The bug only appears when the fleet becomes heterogeneous, which usually happens one host at a time. `TestFastCaptureDoesNotDominate` pins it with two captures that observed exactly one second of CPU each and differ only in rate.

## Pitfalls

- Dividing by the period, which inverts the bias and makes the slowly sampled hosts dominate instead.
- Normalising by capture *duration* rather than sampling period. Duration matters for producing a rate; the value in the merged profile is CPU time, and that comes from the period.
- Scaling once after merging, using the first profile's period. That is the same bug with an extra step that makes it look handled.
