# The Block Profile That Wraps Around

## Intuition

`total` is declared `int64` and returned as `int64`, so the type signature looks right. The loop body pushes the running sum through `int32` on every iteration, which throws away everything above bit 31 each time round. Nanoseconds at production scale pass 2^31 (about 2.1 seconds of accumulated block time) almost immediately.

## Approach

1. Notice the conversion is applied to the *running total*, not to one sample.
2. Add each sample's contribution directly to the 64-bit accumulator.
3. Drop the conversion entirely — every operand is already `int64`.

## Solution

```go
total += s.Count * s.Nanos
```

## Walkthrough

The scale fixture is 100000 samples of `Count: 3, Nanos: 250_000`, so each contributes 750000 nanoseconds and the true total is 75000000000. With the bug, the running total climbs normally until it passes 2147483647 — after 2864 samples — and then `int32(...)` wraps it to a large negative number. The sum keeps sawtoothing and finishes at 1985555968, off by a factor of 38 and unrelated to the real figure.

The monotonicity test makes the mechanism visible: adding 1000 more samples at a time, the total rises to 2000000000 and then *drops* to -2094967296. A single huge sample shows the same thing without any accumulation at all: `int32(1000000 * 1000000)` is -727379968.

With the conversion removed, `total` holds 75000000000 exactly, and `DelayBySite` and `TopSite`, which both route through `TotalDelay`, become trustworthy at production scale too.

## Pitfalls

- `total += int64(int32(s.Count * s.Nanos))`: moves the truncation from the accumulator to each term, which fixes the 100000-small-sample case and still returns -727379968 for one long-blocked site.
- Switching to `uint32`: the total stops going negative, so the monotonicity test looks better, and the value is still wrong.
- Using `float64` for the total: no wraparound, but nanosecond counts above 2^53 stop being exact, and the test compares against an exact integer.
