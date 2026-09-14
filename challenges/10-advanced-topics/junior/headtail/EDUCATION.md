# Split Off The First Element

## Intuition

Taking the head reads one element; taking the tail moves the window forward one slot. Neither needs new storage.

## Approach

1. Return `0, nil, false` when `len(a) == 0`.
2. Return `a[0], a[1:], true`.

## Solution

```go
// HeadTail returns the first element of a and a view of the rest.
//
// The tail shares a's array — no copy. An empty slice has no head, so ok is
// false and the other results are zero.
//
// Examples:
//
// 	HeadTail([]int{1, 2, 3}) => 1, []int{2, 3}, true
func HeadTail(a []int) (head int, tail []int, ok bool) {
	if len(a) == 0 {
		return 0, nil, false
	}
	return a[0], a[1:], true
}
```

## Walkthrough

For a one-element slice, `a[1:]` is valid — slicing up to `len` is allowed — and produces a length-0 view rather than a panic.

## Pitfalls

- Guarding with `len(a) < 2` and rejecting a perfectly good one-element input.
- Building the tail with `append(nil, a[1:]...)`, which copies.
- Returning `a[1:]` before checking the length, which panics on an empty slice.
