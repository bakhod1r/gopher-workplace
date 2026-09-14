# The Top-N That Keeps Everything

## Intuition

`t.items = t.items[:len(t.items)]` is a reslice to the length the slice already has: a statement that compiles, vets clean, reads like a trim and does nothing. The guard above it correctly notices that the slice has outgrown n, and then the body declines to act. `Top` still returns the first n, so the output is right and only the cost is wrong.

## Approach

1. The invariant is that at most n values are retained, so the trim target is `t.n`.
2. The slice is already sorted descending and the insert has already placed the new value, so the values beyond index n are exactly the ones to drop.
3. `t.items = t.items[:t.n]` restores the invariant in place, without allocating.

## Solution

```go
t.items = t.items[:t.n]
```

## Walkthrough

With `NewTopN(100)` and the ascending stream 0, 1, 2, …, every value is larger than everything retained, so the scan stops at index 0 and the insert shifts the whole retained slice by one. With the trim doing nothing, the retained slice is `i+1` long after `i` pushes: at push 101 the scale test sees `Len = 101` against a ceiling of 100, and the shift counter is already growing as `i²/2` — it passes the 20-million budget around push 6300 of 100000.

With `t.items[:t.n]` the slice never exceeds 100 entries, each push shifts at most 100 elements, and 100000 pushes cost about 10 million shifts, inside the budget. The retained storage stays at 100 ints regardless of how long the stream runs, which is the memory property the reporter was written for.

## Pitfalls

- `t.items = t.items[:len(t.items)-1]` — it happens to be equivalent here, because the slice can only ever be one over, but it encodes the wrong invariant and breaks the moment n shrinks.
- `t.items = append([]int(nil), t.items[:t.n]...)` — correct length, but it allocates a fresh backing array on every push, which is a worse regression than the one being fixed.
- Sorting the whole slice on each push instead of inserting: that is the quadratic-with-a-log-factor version the puzzle is about, and it still retains everything unless you trim.
