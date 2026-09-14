# Make Room For Exactly n More

## Intuition

Growth is only needed when the spare room is short. Asking that question first turns the common case into a no-op and the rare case into a single allocation.

## Approach

1. Clamp a negative `n` to 0.
2. Return `a` when `cap(a)-len(a) >= n`.
3. `make` a slice of length `len(a)` and capacity `len(a)+n`, `copy` into it, return it.

## Solution

```go
// Grow returns a slice with the same elements as a and room for n more
// appends without reallocating.
//
// If a already has the room, it is returned untouched. Otherwise a new array
// of exactly len(a)+n is allocated and the elements are copied.
//
// Examples:
//
// 	Grow(make([]int, 2, 2), 6) => len 2, cap 8
func Grow(a []int, n int) []int {
	if n < 0 {
		n = 0
	}
	if cap(a)-len(a) >= n {
		return a
	}
	out := make([]int, len(a), len(a)+n)
	copy(out, a)
	return out
}
```

## Walkthrough

The result keeps `len(a)`, not `len(a)+n` — the caller wants room to append, not `n` zero elements they then have to skip.

## Pitfalls

- Comparing `cap(a) >= n` instead of the spare room, which reallocates when it should not.
- Returning a slice of length `len(a)+n`, which silently inserts zeros.
- Allocating unconditionally, which throws away a perfectly good array on every call.
