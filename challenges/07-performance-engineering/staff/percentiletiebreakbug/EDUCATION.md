# The Percentile That Lands One Rank Late

## Intuition

Nearest rank is defined on one-based ranks: the p-th percentile is the element at rank `ceil(p/100 * n)`. Two conversions are needed to turn that into a slice index — a ceiling instead of a truncation, and a subtraction of one — and `p * n / 100` does neither. The two errors partially cancel, which is why the result is never wildly wrong and why the maximum, clamped back to `n-1`, always looks correct.

`RankOf` in the same file already spells the rule out. The index is simply `RankOf(n, p) - 1`.

## Approach

1. Take the integer ceiling of `p*n/100` with `(p*n + 99) / 100`.
2. Subtract one to convert the one-based rank into a slice index.
3. Leave the clamp below the markers to handle p at the extremes.

## Solution

```go
idx := (p*n+99)/100 - 1
```

## Walkthrough

For `[1 2 3 4]` at p50: the rank is `ceil(2)` = 2, so the answer is index 1, the value 2. The buggy expression gives `50*4/100` = 2, index 2, the value 3 — one rank late. At p25 the ceiling matters instead of the subtraction: the rank is `ceil(1)` = 1 and the answer is 1, while `25*4/100` = 1 gives 2. `TestHeavyDuplicationAtScale` shows why this is not cosmetic: with 100000 samples where each of 100 values repeats 1000 times, p50 should be 49 (rank 50000, the last sample of value 49) and the buggy index 50000 is the first sample of value 50. Every reported percentile sits exactly one bucket high.

## Pitfalls

- `p*n/100 - 1` : fixes the one-based conversion but still truncates, so p25 over four samples comes out at index 0 by luck and p1 over 100 samples reports rank 0.
- `(p*n)/100 + 1` : moves the answer further in the wrong direction; the clamp then hides it at the top end only.
- Rounding with `+50` instead of `+99` : that is a round-half-up rule, not a ceiling, and it disagrees with `RankOf` for every p whose product lands just above a multiple of 100.
