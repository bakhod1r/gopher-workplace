# The Heap Goal That Wrapped Around

## Intuition

`int64(int32(b.LiveBytes) * (100 + b.GOGC) / 100)` does all of its work in 32 bits and only widens the answer afterwards. Two things go wrong before the widening: `int32(b.LiveBytes)` truncates any live set of 2GiB or more, and the product `live * 200` wraps once `live` passes about 10MiB. Converting the wreckage to `int64` at the end preserves it exactly.

## Approach

1. Keep `LiveBytes` in its own 64-bit type — do not narrow it.
2. Widen `GOGC` to `int64` so the multiplication happens in 64 bits.
3. Divide by 100 last, so the percentage keeps its precision.

## Solution

```go
return b.LiveBytes * int64(100+b.GOGC) / 100
```

## Walkthrough

For a 4MiB live set with `GOGC=100`: `int32(4194304)` fits, `4194304 * 200 = 838860800` fits inside `int32`'s 2147483647, and dividing by 100 gives 8388608. Correct — which is why `TestSmallHeaps` passes with the bug present.

For the cache tier's 8GiB live set: `int32(8589934592)` is `8589934592 mod 2^32 = 0`, so the whole expression is 0. `Target` reports a heap goal of 0 bytes against a live set of 8589934592, and `Headroom` comes back at -8589934592 — the controller concludes the process is 8GiB over budget and sheds everything.

`TestTargetGrowsWithTheLiveSet` walks live sets from 1MiB to 1TiB and is the crispest statement of the failure: the targets rise correctly for the first few steps and then collapse to garbage, so a strictly-increasing check fails at the exact power of two where the 32-bit product overflows.

## Pitfalls

- Dividing first (`b.LiveBytes / 100 * int64(100+b.GOGC)`): no overflow, but it throws away up to 99 bytes per hundred and gives the wrong goal for any live set that is not a multiple of 100.
- Widening only the result (`int64(int32(...)) * ...`): the truncation and the wrap have already happened by the time the conversion runs.
- Clamping a negative target to the live set: it hides the symptom the controller sees while every heap goal above 10MiB stays wrong.
