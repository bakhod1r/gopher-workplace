# Every Row Is The Last Row

## Intuition

The scratch buffer exists so the loop allocates once. Storing the scratch slice itself in the result means the result is `n` references to one array, and only the final iteration's bytes survive.

## Approach

1. Copy the scratch bytes into a fresh slice for each entry before appending it to the result.

## Solution

```go
out = append(out, append([]byte(nil), f.scratch...))
```

## Walkthrough

For `[100 7]`, iteration one writes `100` into scratch and stores a slice over it. Iteration two reslices to `f.scratch[:0]` and writes `7`, giving length 1 — so `out[0]` and `out[1]` both point at the same array and both read `7`. Copying per entry keeps the scratch buffer reused for *building* while the results are independent.

## Pitfalls

- "Fixing" it by allocating a new scratch buffer each iteration, which deletes the optimisation instead of the bug.
- Assuming the entries are safe because the loop assigns `f.scratch` fresh each time; assignment replaces the header, not the array, when `strconv.AppendInt` fits in the existing capacity.
- Testing only with equal-width values, where the stale bytes happen to look plausible.
