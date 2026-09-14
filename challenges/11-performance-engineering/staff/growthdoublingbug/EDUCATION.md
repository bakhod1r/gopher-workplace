# The Buffer That Grew Sixty-Four Bytes At A Time

## Intuition

Every reallocation copies everything already in the buffer. The only way the total copy cost stays linear is if the number of reallocations stays logarithmic, and the only way to get that is to make each new capacity a constant factor larger than the last. Adding a fixed 64 bytes gives n/64 reallocations, each copying an average of n/2 bytes: quadratic.

## Approach

1. Compute the new capacity as a multiple of the current one — doubling is the usual factor.
2. Take the larger of that and `need`, so one oversized append is satisfied in a single reallocation.
3. Give a fresh buffer a sensible floor so the first few appends do not reallocate per byte.

## Solution

```go
newCap := max(2*cap(b.buf), need, 64)
```

## Walkthrough

Append 100000 single bytes. With the bug, `grow` runs every 64 bytes — 1563 times — and the k-th one copies 64k bytes, so `BytesCopied` finishes at roughly 64 × 1563² / 2 ≈ 78000000. The test's budget is 4 × 100000 = 400000, so it fails by a factor of about 195, and `Grows` reads 1563 against a budget of 40.

With the fix the capacities run 64, 128, 256, ... 131072: eleven reallocations, and the bytes copied are 64 + 128 + ... + 65536 ≈ 131000, comfortably under 2n. The bytes in the buffer are identical either way, which is why the three correctness tests pass with the bug present — the failure is only visible in the counters.

`TestOneLargeAppendFits` is the reason `need` belongs in the `max`: a 100000-byte append against a zero capacity must not be satisfied by "twice zero".

## Pitfalls

- `newCap := 2 * cap(b.buf)` alone: a fresh buffer has capacity 0, so the buffer never grows and the append reallocates behind your back — or the loop spins forever if you keep the retry.
- `newCap := max(2*cap(b.buf), need)` without a floor: correct, but the first appends reallocate one byte at a time, which shows up as a `Grows` count far above the fixed version's.
- Growing by a percentage below 1.0 of the current size, or by a fixed increment "but a bigger one": a larger constant moves the constant factor, not the asymptotics, and the test at n=100000 still fails.
