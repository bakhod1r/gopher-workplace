# The Prealloc That Became A Prefix

## Intuition

`make([]float64, n)` produces a slice that is already `n` long and full of
zeros. Appending to it does not fill those zeros — it writes after them. The
result is `2n` long: `n` zeros followed by the `n` real values, and the second
half required a reallocation to make room.

## Approach

1. Ask what the loop needs: room, not elements.
2. Give `make` a length of 0 and a capacity of `len(samples)`.
3. The loop is already correct; nothing else changes.

## Solution

```go
out := make([]float64, 0, len(samples))
```

## Walkthrough

For `[]Sample{{"a", 1}, {"b", 2}}` with factor 10, the buggy `make` yields
`[0 0]`. The loop appends 10 and 20, so the result is `[0 0 10 20]`. `Sum` is
blind to this — the extra entries are zeros, and the total is still 30 — which
is why the rollup looked fine. `Label` reads `vals[0]` and `vals[1]` and finds
0 and 0, so every series reads zero. At n = 100000 the appends push past the
100000-element prealloc and the slice reallocates four more times on its way to
200000: `AllocsPerRun` reports 5 where the fix reports 1.

## Pitfalls

- Changing the loop to `out[i] = s.Value * factor` — correct output, but the
  `for range` has no index and the fix would have to leave the marker block.
- `out = out[:0]` after the `make` — this works, but it is a second statement
  papering over a wrong first one; the capacity was what `make` should have
  said.
- Trimming with `out = out[len(samples):]` at the end — right values, right
  length, but the allocation ceiling still fails because the slice grew.
