# The Allocation Rate Climbs Forever On An Idle Process

## Intuition

`TotalAlloc` counts every byte ever allocated by the process. Dividing it by a one-second window answers "how many bytes has this process allocated in its whole life, per second of the last window" — a number that grows without bound as the process ages.

## Approach

1. Subtract the previous reading's `Total` from the current one.

## Solution

```go
bytes := float64(rs[i].Total - rs[i-1].Total)
```

Because `Total` is monotonic and unsigned, the subtraction is safe on ordered readings; readings that arrive out of order should be rejected before this point, not clamped here.

## Walkthrough

For `{0, 1000}` then `{1000, 3000}`, 2000 bytes were allocated in one second, so the rate is 2000. The bug reports 3000 — and had the process previously allocated a gigabyte, it would report a gigabyte per second while allocating nothing. Example 2 is the decisive case: an idle window where the delta is exactly zero but the cumulative value is not.

## Pitfalls

- The same mistake with `NumGC`, `PauseTotalNs`, or any `/proc` counter.
- Subtracting unsigned counters that can reset when the process restarts — the wraparound produces an enormous spike.
- Sampling on a wall clock that can step backwards, making `elapsed` negative or zero.
