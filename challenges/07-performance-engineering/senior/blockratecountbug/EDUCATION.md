# Sampled Counts Are Not Real Counts

## Intuition

At rate `r` the runtime records roughly one event in `r`. Both the recorded count and the recorded delay are therefore about `1/r` of reality, and both need the same multiplier to become an estimate of it.

## Approach

1. Scale the event count by the rate, exactly as the delay is scaled.

## Solution

```go
e.Events += s.Count * int64(rate)
e.DelayNS += s.DelayNS * int64(rate)
```

## Walkthrough

With `rate` 10 and a sample of 2 events over 100ns, the estimate is 20 events over 1000ns — a mean of 50ns per event, the same mean the raw sample shows. Leaving the count unscaled gives 2 events over 1000ns, a mean of 500ns: inflated by exactly the rate. That is why the rate-independence test catches it while the totals test alone might not.

## Pitfalls

- Dividing instead of multiplying, which is the same mistake pointing the other way.
- Reporting the scaled counts as exact; they are estimates, and at low event counts the sampling error is large.
- Forgetting that `SetBlockProfileRate` takes nanoseconds for the *duration* variant of the knob — read what the rate you were given actually means before scaling by it.
