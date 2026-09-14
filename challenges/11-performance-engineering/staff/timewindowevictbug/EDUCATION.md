# The Sliding Window That Never Slides

## Intuition

The eviction loop drops `w.samples[0]` — the oldest sample — but decides whether to drop it by looking at `w.samples[len-1]`, the sample that was appended a line earlier. That sample's timestamp is the current time, and the cutoff is the current time minus the horizon, so the condition is false on the very first check and the loop body never runs. Nothing is ever evicted, and the window is an append-only log.

## Approach

1. The condition must ask about the sample that would be removed, not the one just added.
2. Test the front of the queue: `w.samples[0].TS < cutoff`.
3. Because the comparison is strict, a sample exactly `horizon` old (`TS == cutoff`) is retained, which is what the horizon test requires.

## Solution

```go
for len(w.samples) > 0 && w.samples[0].TS < cutoff {
```

## Walkthrough

`NewWindow(10)`, then `Add(1, 1)` and `Add(20, 2)`. On the second call `cutoff = 20 - 10 = 10`. The buggy condition reads the newest sample, `TS = 20`, and asks `20 < 10` — false, so both samples stay and `Len` is 2. With the front sample, `1 < 10` is true: the sample at ts=1 is dropped, `Evicted` becomes 1, and the loop then sees `20 < 10` and stops.

The scale test walks 100000 timestamps with a horizon of 100 and fails on the 102nd sample with the bug, because the retained set has already exceeded `horizon+1`. Fixed, the window holds exactly the 101 samples from ts 99899 to 99999 and reports 99899 evictions.

## Pitfalls

- Changing `<` to `<=` as well: that drops the sample exactly one horizon old, which the specification keeps, and quietly shrinks every window by one.
- Evicting from the back (`w.samples = w.samples[:len-1]`) to match the condition: that throws away the newest sample and keeps the stale ones.
- Truncating to a fixed count instead of a time cutoff: it bounds memory but stops being a time window the moment the arrival rate changes.
