# The Sketch With Constant-Width Buckets

## Intuition

A bucket of constant width `w` reports values with error up to `w/2`. As a
fraction of the value, that is `w/(2v)` — tiny when `v` is large and unbounded
as `v` shrinks. A relative-accuracy sketch has to make the bucket width scale
with the value, which means each boundary is the previous one multiplied by a
constant, not incremented by one.

## Approach

1. Recognise `gamma = (1+alpha)/(1-alpha)` as the ratio already computed in
   `New`.
2. Advance the boundary by multiplying rather than adding.
3. Everything else — the search, the midpoint, the error formula — is already
   correct for geometric buckets.

## Solution

```go
return lo * s.gamma
```

## Walkthrough

With `alpha = 0.01` the buggy step is 0.02, so the boundaries run 0.001, 0.021,
0.041, ... Any value in (0.001, 0.021] is reported as the midpoint 0.011: for
v = 0.005 that is a relative error of 0.545, fifty-four times the promised
0.01. At v = 500 the same 0.02-wide bucket gives an error near 2×10^-5, which
is why the large-value test passes with the bug present. Covering 0.001 to 1000
in steps of 0.02 also takes about 50000 buckets. Multiplying by
gamma = 1.0202 makes the bucket around any `v` have width `v(gamma-1)/gamma`,
so the midpoint is within `(gamma-1)/(gamma+1) = alpha` of every value in it —
exactly the guarantee — and the whole range needs 691 buckets.

## Pitfalls

- `lo + s.step*lo` — this is `lo * (1 + alpha*2)`, close to gamma for small
  alpha but not equal to it, so the error bound is violated at the margin.
- Shrinking `step` to fix the small end — the error bound improves but the
  bucket count explodes further; the whole point of geometric buckets is
  bounded memory.
- `lo * (1 + s.alpha)` — the ratio between the midpoint and the bucket edges no
  longer works out to `alpha`; the guarantee needs `(1+a)/(1-a)`, not `1+a`.
