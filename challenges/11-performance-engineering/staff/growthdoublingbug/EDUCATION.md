# The Sample Buffer Reallocates On Every Append

## Intuition

Growing by a constant means the buffer is full again immediately, so almost every append allocates a new array and copies the old one. The total copy work is `1 + 2 + ... + n`, which is quadratic. Doubling instead means the `k`-th growth copies `2^k` elements and the sum over all growths is bounded by `2n` — linear, with only `log n` allocations.

## Approach

1. Grow by a multiplicative factor.

## Solution

```go
newCap := cap(s.buf) * 2
```

The existing floor of 8 handles the zero-capacity start, where doubling alone would stay at zero.

## Walkthrough

For 400,000 samples the buggy version performs about 400,000 allocations and copies eight×10¹⁰ bytes; doubling performs about 16 allocations after the floor and copies under 7 MB in total. The growth-count test is the sharper of the two: it fails deterministically at 40, without depending on how fast the machine is.

Note the factor need not be 2 — Go's own runtime uses a smaller factor for large slices to waste less memory. Anything above 1 gives amortised linear behaviour; the constant step is the only choice that does not.

## Pitfalls

- `newCap := cap + cap/4` starting from a capacity of 0 or 1, where integer division makes the step zero and the loop never grows.
- Growing correctly but copying with a loop instead of `copy`, which is correct and much slower.
- Reserving the exact final size when it is known and then still doubling on top of it.
