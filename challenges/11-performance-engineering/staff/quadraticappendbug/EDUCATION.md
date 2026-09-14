# The Result Rebuilt Once Per Batch

## Intuition

Allocating a slice of exactly `len(out) + len(b)` on every batch means every
element collected so far is copied again for each remaining batch. Element 0
gets copied once per batch in the whole input. `append` instead grows the
backing array geometrically, so across the entire build each element is moved
a small constant number of times on average.

## Approach

1. Replace the allocate-and-copy block with a single append of the batch.
2. Count only the elements of the batch as copied.
3. Leave the surrounding loop and the initial `make` alone.

## Solution

```go
out = append(out, b...)
f.Copied += len(b)
```

## Walkthrough

Three batches of three: the buggy version copies 0+3, then 3+3, then 6+3 — 18
element moves for 9 elements. The fix copies 3, 3, 3 — exactly 9. At 10000
batches of 10, n is 100000 and the buggy total is about
10 × 10000² / 2 = 5×10^8 element moves, against a ceiling of 4n = 400000. The
fixed version's `Copied` is exactly 100000; the appends themselves also move
elements during growth, but that cost lives inside `append`, is amortised O(n),
and is not what the counter is measuring.

## Pitfalls

- Preallocating with `make([]int, 0, Count(batches))` before the loop — a fine
  optimisation, but it lives outside the marker block and does not by itself
  stop the per-batch rebuild.
- `out = append(out, b...)` while leaving `f.Copied += len(out) + len(b)` — the
  build is now linear but the instrument still reports quadratic.
- Appending element by element in an inner loop — same asymptotics, but it
  gives up the bulk copy `append` does for a variadic slice.
