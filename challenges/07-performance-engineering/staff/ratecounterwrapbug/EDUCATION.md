# The Delta That Went Backwards

## Intuition

The hardware register counts modulo 2^32. Subtracting two readings in `uint32`
also works modulo 2^32, so the result is the true forward distance whether or
not the register wrapped in between. Widening both readings to `int64` first
throws that property away: the subtraction now happens in a range wide enough
to produce a negative number, and the wrap information is gone.

## Approach

1. Do the subtraction in the register's own width, `uint32`.
2. Widen only the result, which is already the correct non-negative delta.

## Solution

```go
d := uint64(now - c.last)
```

## Walkthrough

Take `last = 0xFFFFFFF0` (4294967280) and `now = 0x0000000F` (15) — the
register advanced 31 counts and rolled over. In `uint32`, `15 - 4294967280`
evaluates modulo 2^32 to 31. Widened first, `int64(15) - int64(4294967280)` is
-4294967265, and `uint64` of that is 18446744069414584351. That single reading
both produces a nonsense rate and corrupts the running total. The scale test
drives 20 million steps of 1000 events, crossing the boundary four times: the
buggy total ends up short by exactly 4 × 2^32, while the fix reports
20000000000 exactly.

## Pitfalls

- `if now < c.last { d += 1 << 32 }` bolted onto the signed version — it gets
  the arithmetic right, but it is a special case for something the unsigned
  type does for free, and it assumes at most one wrap per interval.
- Widening the counter fields to `uint64` — that changes the struct to model
  something the hardware does not provide; the register really is 32 bits.
- `uint64(math.Abs(...))` — the absolute value of a wrapped delta is not the
  delta; for the example above it gives 4294967265 instead of 31.
