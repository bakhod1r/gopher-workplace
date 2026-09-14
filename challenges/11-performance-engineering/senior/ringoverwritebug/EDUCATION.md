# The Window That Will Not Slide

## Intuition

In a full ring, writing the new sample into `buf[start]` destroys the oldest value. The slot that now holds the *new* oldest value is the next one round, so `start` has to move with it.

## Approach

1. Advance `start` by one modulo the buffer length after overwriting.

## Solution

```go
r.start = (r.start + 1) % len(r.buf)
```

## Walkthrough

With capacity 3 and pushes 1..5: after 1,2,3 the buffer is `[1 2 3]`, `start=0`. Push 4 overwrites slot 0 giving `[4 2 3]`; `start` must become 1 so the window reads slots 1,2,0 → `[2 3 4]`. The planted `start = 0` leaves the window reading `[4 2 3]`, and push 5 overwrites slot 0 again — so samples 2 and 3 never leave and sample 4 is lost entirely.

## Pitfalls

- Using `r.start++` without the modulo, which walks off the end of the buffer.
- Incrementing `count` in the full branch too, which makes `Slice` read stale slots twice.
- Resetting `start` on wrap "because it went round" — the wrap is what the modulo already does.
