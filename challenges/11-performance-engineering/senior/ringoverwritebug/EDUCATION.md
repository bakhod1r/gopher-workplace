# The Latency Window Reports Old Samples As New

## Intuition

In a full ring, the slot about to be overwritten holds the oldest surviving sample. That slot is `r.pos`. Reading from index 0 instead starts in the middle of the sequence, so the output is a rotation of the truth.

## Approach

1. Start at `r.pos` when the buffer is full.
2. Before it fills, `r.pos == r.count` and the oldest sample is at 0 — one expression covers both cases.

## Solution

```go
start := (r.pos - r.count + len(r.buf)) % len(r.buf)
```

## Walkthrough

`NewRing(3)` fed 1,2,3,4 holds `[4 2 3]` with `pos == 1`. The correct start is `(1-3+3)%3 == 1`, so the walk is 2, 3, 4. The buggy start of 0 yields 4, 2, 3 — every value is present, which is why totals and averages computed from it are right and only order-sensitive readings (a trend line, a "last sample", a diff against the previous window) go wrong.

## Pitfalls

- `r.pos - r.count` without adding `len(r.buf)` before the modulo: Go's `%` keeps the sign, so a negative index panics.
- Returning `r.buf` itself, which later `Add` calls mutate under the reader.
- Incrementing `count` past the buffer length, which makes the walk emit stale samples twice.
