# The Chunked Copy That Restarts Every Chunk

## Intuition

A chunked copy has two cursors that advance together. `copy(dst[off:], src[0:end])` advances only the destination: the source window keeps starting at 0 and keeps getting longer, so chunk k re-reads everything from the beginning. That is both wrong data and quadratic work.

## Approach

1. Give the source the same window as the destination: `[off:end]`.
2. Bound the destination side too, so `copy` cannot spill past the chunk.
3. `c.copied += n` then counts each source byte exactly once.

## Solution

```go
n := copy(dst[off:end], src[off:end])
```

## Walkthrough

With `src = "abcdefgh"` and `chunk = 2`: at `off = 0` the buggy call copies `src[0:2]` into `dst[0:]`, giving `"ab"` — correct by accident. At `off = 2` it copies `src[0:4]` into `dst[2:]`, writing `"abcd"` from index 2. Each later chunk overwrites the tail with another prefix, and the result is `"abababab"`.

The counter shows the cost. `copy` returns the smaller of the two lengths, so at `off` it copies `min(n-off, off+chunk)` bytes — small chunks early, then the whole remaining destination. Over a 100000-byte payload with 512-byte chunks that sums to 4932928 bytes: 49 times the payload, for a transfer that should touch each byte once. The test asserts `Copied() <= 4*n`, a deliberately loose bound that linear code passes with room to spare and quadratic code misses by an order of magnitude.

With both windows moving, `Copied()` is exactly 100000, `Chunks()` is 196 as expected, and `dst` equals `src`.

## Pitfalls

- `copy(dst[off:], src[off:end])`: correct output and correct byte count, but the destination window is unbounded, so a destination longer than the source silently accepts a spill from a later change.
- `copy(dst[off:end], src[0:end-off])`: the counts look right and the data is still wrong — that copies the payload's prefix into every chunk.
- Judging the fix with a stopwatch: 4.9 MB of memmove finishes in well under a millisecond, so timing this reliably is hopeless. The byte counter is the assertion.
