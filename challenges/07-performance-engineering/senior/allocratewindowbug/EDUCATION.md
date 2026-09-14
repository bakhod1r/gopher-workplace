# The Allocation Rate That Went To The Moon

## Intuition

An allocation rate is a difference of a counter that only goes up. `HeapAlloc` is not that counter — it drops on every collection — and because it is a `uint64`, a drop does not become a negative delta, it becomes an enormous positive one.

## Approach

1. Difference the cumulative allocation counter instead of the live heap.

## Solution

```go
delta := b.TotalAlloc - a.TotalAlloc
```

## Walkthrough

In the second example 4000 bytes were allocated over two seconds while the collector took the live heap from 3000 down to 500. `TotalAlloc` gives `14000-10000 = 4000`, so 2000 bytes/second. `HeapAlloc` gives `500-3000` in unsigned arithmetic, which is `18446744073709549116` — the spike on the dashboard. Since `TotalAlloc` never decreases, its difference is always a real, non-wrapping quantity.

## Pitfalls

- "Fixing" the wrap by clamping to zero, which hides every window containing a collection instead of measuring it.
- Converting to `int64` before subtracting: right for a live-heap delta (see `LiveHeapDelta`), still the wrong series for a rate.
- Forgetting that `TotalAlloc` itself wraps at 2^64 — after roughly 18 exabytes; not your problem this week.
