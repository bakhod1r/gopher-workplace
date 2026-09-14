# The Result That Belongs To The Pool

## Intuition

`out := b` copies the slice header. Both names still point at the same array, and that array goes straight back into the pool on the next line — so the caller is handed memory the pool is about to reissue.

## Approach

1. Copy the encoded bytes into a slice the caller owns before the buffer is recycled.

## Solution

```go
out := append([]byte(nil), b...)
```

(`bytes.Clone(b)` and `slices.Clone(b)` are the same fix, but they need an
import added outside the markers.)

## Walkthrough

`Encode(p, 1, "a")` writes `1:a` and returns a slice over the pooled array. `Encode(p, 2, "b")` takes that very array back out, reslices it to zero, and writes `2:b` over the same three bytes — so the caller's first result now reads `2:b`. Cloning makes the returned bytes independent, and the pool keeps its buffer.

## Pitfalls

- Returning a `string(b)` conversion instead: correct, but a different API; here the signature is fixed.
- Cloning and then also putting the *clone* into the pool, which grows the free list without bound.
- Not putting the buffer back at all — the test checks the pool still receives it, because the fix must keep the optimisation.
