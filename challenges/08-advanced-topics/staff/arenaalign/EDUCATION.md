# The Arena Hands Back Regions On Odd Addresses

## Intuition

A bump allocator's cursor is wherever the last region ended, which has no relationship to what the next region needs. Alignment means rounding that cursor *up* to the next multiple of `align` before carving, and treating the skipped bytes as spent.

## Approach

1. Round the cursor up to the next multiple of `align`.
2. Let the existing bound check run on the rounded value.

## Solution

```go
start := (b.off + align - 1) &^ (align - 1)
```

## Walkthrough

Because `align` is a power of two, `align - 1` is a mask of the low bits, and `&^` clears exactly those — so the expression is the standard round-up with no division and no branch. The guard at the top of `Carve` is what makes that valid: a non-power-of-two `align` would make the mask meaningless, and it is rejected before this line.

The bound check below the markers already compares `start` against `len(b.buf)` and then checks the remaining space, so rounding past the end is handled without a second test — and because `b.off` is only updated after the check, a refused request consumes nothing, padding included.

The backing array is allocated once in `NewBump`; the three-index slice `b.buf[start:end:end]` caps the region's capacity so a caller's `append` allocates a new array instead of writing over the next region.

## Pitfalls

- Rounding with `%`: correct, slower, and it hides the power-of-two requirement that makes the mask form safe.
- Rounding the *end* rather than the start, which leaves the region itself misaligned.
- Assuming the region's address is aligned because its offset is; that holds only because the backing array is allocated at an alignment at least as strict, which is true of `make([]byte, n)` up to 8 but not for stricter requirements.
