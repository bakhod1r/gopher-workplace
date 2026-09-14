# The Reset That Frees The Buffer

## Intuition

Reuse is entirely about the backing array. `e.buf = nil` drops the reference to it, so the next `append` starts from nothing and allocates — the encoder becomes a plain allocator that happens to have a `Reset` method.

## Approach

1. Reslice the buffer to zero length instead of dropping it.

## Solution

```go
e.buf = e.buf[:0]
```

## Walkthrough

`NewEncoder` allocates 256 bytes of capacity. After one record, `Reset` with `nil` leaves `cap` at 0, so the next `AppendInt` allocates a small buffer and then grows it again — one or more allocations per record, forever. `e.buf[:0]` keeps the 256 bytes (or whatever the buffer has grown to), so `AllocsPerRun` over a warm encode loop reports 0.

## Pitfalls

- `e.buf = make([]byte, 0, 256)` "resets to the original size": still one allocation per record, and it also throws away legitimately grown capacity.
- `clear(e.buf)` zeroes the bytes but leaves the length, so the next append writes after 256 zero bytes.
- Measuring with a cold encoder: the first iterations allocate while the buffer grows, which is why the test warms up before calling `AllocsPerRun`.
