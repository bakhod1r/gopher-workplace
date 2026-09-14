# Short Records Arrive Padded With Zeros

## Intuition

`make([]byte, n)` produces `n` zero bytes. `copy` overwrites the first `min(len(dst), len(src))` of them and leaves the rest as they were. Returning `dst` therefore returns the payload followed by however much of the buffer went unused.

## Approach

1. Use `copy`'s return value as the result's length.

## Solution

```go
return dst[:copy(dst, src)]
```

## Walkthrough

For `Fit([]byte("hi"), 8)` the copy moves 2 bytes and returns 2, so the result is `dst[:2]` — two bytes, no padding. For `Fit([]byte("hello"), 3)` it moves 3 and the truncation the contract asks for falls out of the same expression, because `copy` stops at the shorter side.

The aliasing test guards the other property the fresh buffer provides: the result owns its storage, so a later write to `src` cannot reach it. That is why this is a copy rather than `src[:n]`.

The empty cases work without special handling: `make([]byte, 0)` is non-nil, and `copy` of nothing returns 0.

## Pitfalls

- `dst[:len(src)]` instead of the copy count, which panics when `src` is longer than `n`.
- Reusing one `dst` across records and returning views of it, which trades the padding bug for an aliasing bug.
- Treating the padded result as harmless because the payload is intact; a length-prefixed protocol and a hash both disagree.
