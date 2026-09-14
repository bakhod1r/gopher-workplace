# Two Histograms Merge Into Nonsense

## Intuition

Bucket `i` means `[i*Width, (i+1)*Width)`. Two histograms are addable when that mapping is the same, which depends only on `Width`. Length says how far the tail has been observed and has no bearing on comparability — the code below the guard already handles unequal lengths by zero-padding.

## Approach

1. Compare `a.Width` and `b.Width`.

## Solution

```go
if a.Width != b.Width {
```

## Walkthrough

The buggy guard passes `{10,[1 2]}` with `{100,[3 4]}` — same length, wildly different meaning — and adds 30ms traffic to 300ms traffic. It then rejects `{10,[1 2]}` with `{10,[3]}`, which is the ordinary case of one replica having seen no slow request yet. Both failures come from checking the field that was easiest to reach rather than the one the invariant is about.

## Pitfalls

- Guards that assert on a proxy for the real invariant; state the invariant in the condition.
- Rescaling one histogram into another's buckets to "make it work" — you can only merge coarse into fine by guessing at a distribution.
- Returning a merged histogram that aliases one input's `Counts` slice, so later writes to the result corrupt the source.
