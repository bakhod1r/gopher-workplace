# The Block Profile Under-reports By Exactly The Sample Rate

## Intuition

A sampling profiler at rate `r` records roughly one event in every `r`. Recovering an estimate of reality means multiplying the observed count back up by `r`. Reporting the raw sample count reports the profiler's bookkeeping instead of the program's behaviour — and the error scales with the very knob an engineer turns to get more detail.

## Approach

1. Multiply the sample count by `rate`.

## Solution

```go
out[s.Name] += s.Samples * int64(rate)
```

## Walkthrough

Three samples at rate 100 estimate 300 events. At rate 1 the multiplication is the identity, so a profile taken with full sampling looks correct — which is exactly how this survives local testing and fails in production, where the rate is turned down to keep the overhead affordable.

## Pitfalls

- Comparing two profiles captured at different rates without normalising both; the ranking changes even when the program does not.
- Presenting an estimate as an exact count; at a coarse rate a site with one sample may have blocked once or twice that.
- Applying the scale to the cycle totals as well when the profiler already scaled those — check which fields the source has pre-adjusted.
