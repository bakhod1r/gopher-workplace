# Report Length And Capacity

## Intuition

The slice already carries both numbers; nothing needs computing. Printing them is how retention bugs stop being mysterious.

## Approach

1. Return `len(a), cap(a)`.

## Solution

```go
// Shape returns the length and capacity of a.
//
// Length is how many elements are addressable; capacity is how many the
// backing array can hold from the slice's start before it must grow.
//
// Examples:
//
// 	Shape(make([]int, 2, 8)) => 2, 8
func Shape(a []int) (length, capacity int) {
	return len(a), cap(a)
}
```

## Walkthrough

`a[6:]` has capacity 2 because the array ends two elements later — the capacity a slice reports is always relative to where its own view begins.

## Pitfalls

- Returning capacity first; the order of the results is part of the contract.
- Special-casing nil, when both builtins already return 0 for it.
- Assuming capacity shrinks when you reslice to a shorter length — only the third index does that.
