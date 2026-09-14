# The Reservation That Counts The Wrong Thing

## Intuition

`Grow` takes a byte count. `len(fields)` is a field count. For 512 fields of twelve bytes each, the encoder reserves 512 bytes and then writes 6655 — so the builder grows by doubling underneath, copying everything it has written each time. The reservation is present, looks deliberate, and buys nothing.

## Approach

1. Work out the exact output size: every field's bytes plus one separator between neighbours.
2. `SizeOf` already computes that, and `Join` already relies on it being right.
3. Reserve that many bytes once, before the write loop.

## Solution

```go
b.Grow(SizeOf(fields))
```

## Walkthrough

With 512 fields of twelve bytes, the output is 512*12 + 511 = 6655 bytes. `Grow(512)` gives the builder 512 bytes; writing 6655 makes it reallocate to 1024, 2048, 4096, 8192 and copy the accumulated bytes each time. `AllocsPerRun` measures 8. With `Grow(6655)` the builder allocates its buffer once and `String` hands the same bytes back without copying, so the measurement is exactly 1 — the ceiling the test enforces.

The eight-field case shows the same shape at small scale: 4 allocations with the field count, 1 with the byte count.

## Pitfalls

- `b.Grow(len(fields) * 16)` — a guess that happens to be big enough for this fixture and reallocates the moment a field is longer.
- Calling `Grow` inside the write loop: `Grow(n)` reserves n bytes *beyond* the current length, so per-iteration calls both over-reserve and keep the growth checks on the hot path.
- Switching to `strings.Join` and dropping the separator byte: it allocates once too, but the encoder needs the byte-level control and the puzzle is the reservation, not the API.
