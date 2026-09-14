# The Index That Rebuilds Itself

## Intuition

Appending a name to `names` invalidates exactly one map entry: the new one.
Every other name already maps to the right position, and appending did not move
any of them. Rebuilding the whole map does `len(names)` writes to fix one.

## Approach

1. Drop the `make` and the loop.
2. Write the single entry for the name just appended, at position
   `len(ix.names) - 1`.
3. Count it as one step so the instrumentation still reflects the real work.

## Solution

```go
ix.pos[name] = len(ix.names) - 1
ix.Steps++
```

## Walkthrough

Insert `a`, then `b`, then `c`. The rebuilding version does 1 + 2 + 3 = 6 map
writes; the incremental version does 3. The gap is the triangular number: for
n symbols the rebuild does n(n+1)/2 writes plus n map allocations. At n = 5000
the test measures `Steps = 12502500` against a ceiling of 20000 — a factor of
625 — and the map allocations on top of that are what make the real loader
look wedged. The duplicate guard at the top of `Insert` is unaffected: a repeat
name returns before the append, so it neither grows `names` nor moves anything.

## Pitfalls

- `ix.pos[name] = len(ix.names)` — off by one, because `append` already ran.
- Keeping the loop but starting it at the last index — that is the fix written
  the long way, and it is easy to get the loop bound wrong.
- Deleting the `ix.Steps++` entirely to satisfy the ceiling — the counter is
  the instrument, not the problem; a load that does no counted work but still
  rebuilds is a fake fix, and `TestStepsPerInsertIsConstant` is not what proves
  correctness here.
