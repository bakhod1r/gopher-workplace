# Capacity Grows In Jumps, Not One At A Time

## Intuition

`append` writes into spare capacity when there is any. When there is none it allocates a larger array — larger by a factor, not by one element — copies the contents, and returns a slice over the new array. So capacity is a staircase: flat for several appends, then a jump.

## Approach

1. Clamp a negative `n` to zero.
2. Append `n` elements to a nil slice.
3. Return `cap` of the result.

## Solution

```go
func CapAfterAppends(n int) int {
	if n < 0 {
		n = 0
	}
	var s []int
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return cap(s)
}
```

## Walkthrough

A nil slice has length and capacity 0 and is perfectly usable as an append target — that is why no `make` is needed. The first append allocates room for exactly one element, so `CapAfterAppends(1)` is 1; by the third the capacity has jumped to 4.

The tests deliberately compare against a locally built slice rather than a table of expected numbers. Go's growth policy changed in 1.18 for large slices and could change again; a puzzle that asserted "3 gives 4" as a law would be asserting something the language does not promise.

When the final size is known, `make([]int, 0, n)` skips the staircase entirely — one allocation, no copying.

## Pitfalls

- `make([]int, n)` when you meant `make([]int, 0, n)`: the first gives `n` zero values and then appends past them.
- Assuming capacity always doubles; above a few hundred elements the factor shrinks.
- Keeping a large-capacity slice alive after trimming it to a few elements — the whole array stays allocated.
