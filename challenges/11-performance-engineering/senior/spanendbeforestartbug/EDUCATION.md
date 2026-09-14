# A Trace Span That Ends Before It Starts

## Intuition

The guard is meant to reject impossible spans. It rejects the one case that is possible — an instantaneous span — and lets every impossible one through, where the negative duration silently subtracts from the total.

## Approach

1. Drop when `End` is strictly before `Start`.

## Solution

```go
if s.End < s.Start {
```

## Walkthrough

`{b, 50, 40}` yields `40-50 == -10`. Added to a legitimate 10, the total becomes 0 and the batch appears to have taken no time. With the fix that span is dropped and `Dropped` becomes 1, so the total is 10 and the trace also reports that one span was unusable. `{a, 5, 5}` contributes 0 either way in the total — but under the bug it inflates `Dropped`, hiding how much data was actually lost to skew.

## Pitfalls

- Taking the absolute value of a negative duration, which turns bad data into plausible-looking bad data.
- Clamping to zero instead of dropping, which under-reports without recording that anything was wrong.
- Measuring spans with `time.Now()` differences rather than a monotonic reading — `time.Since` on a stored `time.Time` is monotonic and cannot produce this.
