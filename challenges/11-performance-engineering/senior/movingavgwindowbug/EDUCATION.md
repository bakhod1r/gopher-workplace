# The Smoothed Line Drifts Away From The Data

## Intuition

The invariant is that after `sum += samples[i]` the sum covers indices `i-w` through `i` — one too many. The element to remove is the oldest, `samples[i-w]`. Subtracting `samples[i-w+1]` removes an element that is still inside the window and leaves the one that left it in.

## Approach

1. Subtract `samples[i-w]`.

## Solution

```go
sum -= samples[i-w]
```

## Walkthrough

For `[1 2 3 4]` with `w == 2`: the first window is `1+2`, average 1.5. At `i == 2` the sum becomes 6, and the correct removal is `samples[0] == 1`, giving `5/2 == 2.5`. The bug removes `samples[1] == 2`, giving `4/2 == 2` — and, worse, index 0 is never removed at all, so its weight rides along in every later window. That is the upward drift.

## Pitfalls

- Recomputing each window with an inner loop; it is correct, but turns an O(n) pass into O(n·w).
- Accumulating `float64` over very long series, where the carried sum loses precision — Kahan summation or periodic recomputation fixes it.
- Emitting a value before the first window is full, which reports an average over fewer than `w` samples.
