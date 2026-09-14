# The Pool Keeps Megabytes Of Payloads Nobody Can Reach

## Intuition

`b.rows = b.rows[:0]` changes only the length. The backing array is untouched, and every slot in it still holds a `[]byte` header pointing at a payload. Those payloads stay reachable — through the batch, through the pool, for the life of the process — even though no code can read them any more.

## Approach

1. Zero the visible elements first, then shrink to zero length.

## Solution

```go
clear(b.rows)
b.rows = b.rows[:0]
```

`clear` on a slice zeroes `len(s)` elements, so it must run before the reslice, not after.

## Walkthrough

The leak has the shape that makes it hard to find: nothing grows without bound in the code's own accounting, the batches genuinely are empty, and the payloads are only reachable through slots the program never reads. `Retained` exists in this puzzle to make that visible; in production the equivalent is a heap profile showing live objects with no live owner.

Keeping the capacity is the other half of the contract — that is what the pool is for. `b.rows = nil` would also release the payloads and would throw away the storage the pool was recycling.

## Pitfalls

- Clearing after the reslice, which zeroes nothing because the length is already 0.
- The same bug one level down: a pooled `[]byte` that is `[:0]`-reset holds no references, so it needs no clear; a pooled `[]*T` does.
- Assuming the GC will "notice" — reachability is the only rule it applies, and an unreachable-looking slot in a reachable array is reachable.
