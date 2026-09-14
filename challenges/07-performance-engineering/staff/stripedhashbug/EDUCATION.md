# The Striped Table With One Live Stripe

## Intuition

`hash32` returns a 32-bit FNV-1a value widened into a `uint64`. Bits 32 through 63 of that value are always zero. `h >> 32` therefore discards the entire hash and produces 0, so `0 % 16` selects stripe 0 for every key that has ever existed. The table is correct — it is a single-mutex map wearing sixteen mutexes.

## Approach

1. Recognise that the shift assumes a 64-bit hash while `hash32` produces 32 significant bits.
2. Take the modulus of the hash itself.
3. Keep the `uint64(len(c.stripes))` conversion so the arithmetic stays unsigned and the result is always in range.

## Solution

```go
return int(h % uint64(len(c.stripes)))
```

## Walkthrough

`hash32("key-0")` is some value below 2^32. Shifting it right by 32 leaves 0, so `indexOf` returns 0. The test that adds 100000 distinct keys then sees `Load()` report `[100000 0 0 ... 0]`: one stripe holds the whole table and the other fifteen mutexes are never taken. `Total()` is still exactly 100000, which is why the correctness tests pass and only the distribution assertions fail.

With `h % 16`, the same 100000 keys land roughly 6250 per stripe — every stripe is non-zero and none exceeds the fourfold fairness bound the test enforces. The concurrent writer test then spreads across sixteen mutexes instead of serialising on one.

## Pitfalls

- `int(h) % len(c.stripes)` — on a 32-bit platform `int(h)` can be negative, and a negative modulus indexes out of range.
- Widening `hash32` to 64 bits so the shift "works": that changes the hash function rather than the index, and the low bits were never the problem.
- Using `h & uint64(len(c.stripes))` instead of `%`: masking only works with `len-1` and only when the stripe count is a power of two.
