# Blank It Without Reallocating

## Intuition

Zeroing is a write over memory that already exists. `clear` is the direct spelling of that, and the runtime turns it into a single bulk memclr.

## Approach

1. Call `clear(b)`.
2. Return `b`.

## Solution

```go
// Zero sets every element of b to 0 and returns b.
//
// Length and capacity are unchanged — the same backing array is reused, so
// the caller's other views of it see the zeros too.
//
// Examples:
//
// 	Zero([]int{1, 2}) => []int{0, 0}
func Zero(b []int) []int {
	clear(b)
	return b
}
```

## Walkthrough

`clear` on a nil slice is a no-op because `len(nil)` is 0, so the empty case needs no guard.

## Pitfalls

- Returning `make([]int, len(b))`, which allocates and drops the caller's array.
- Reslicing to `b[:0]`, which hides the elements instead of zeroing them.
- Assuming `clear` also resets capacity — it does not touch the header at all.
