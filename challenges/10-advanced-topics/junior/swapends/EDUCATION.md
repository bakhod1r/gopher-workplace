# First And Last, In Place

## Intuition

Go evaluates the whole right-hand side before assigning any of it, so the two-element swap is a single statement with no scratch variable.

## Approach

1. Return `a` when `len(a) < 2`.
2. Assign `a[0], a[len(a)-1] = a[len(a)-1], a[0]`.
3. Return `a`.

## Solution

```go
// SwapEnds exchanges the first and last elements of a and returns it.
//
// The swap happens in a's own array, so the caller's other views see it.
// Slices shorter than two elements are returned unchanged.
//
// Examples:
//
// 	SwapEnds([]int{1, 2, 3}) => []int{3, 2, 1}
func SwapEnds(a []int) []int {
	if len(a) < 2 {
		return a
	}
	a[0], a[len(a)-1] = a[len(a)-1], a[0]
	return a
}
```

## Walkthrough

For a one-element slice `a[0]` and `a[len(a)-1]` are the same slot, so the guard is about clarity as much as safety — but for a nil slice it is what prevents an index panic.

## Pitfalls

- Writing `a[0] = a[len(a)-1]` then `a[len(a)-1] = a[0]`, which loses the first value.
- Computing `len(a)-1` before the guard, which is -1 for an empty slice.
- Returning a rebuilt slice, which allocates and hides the mutation from the caller.
