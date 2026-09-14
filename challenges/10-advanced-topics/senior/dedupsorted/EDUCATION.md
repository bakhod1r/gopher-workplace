# Collapse Runs In Place

## Intuition

After a scan of `i` elements the survivors occupy the first `w` slots, and `w <= i` always. That gap is exactly the room the compaction needs, so no extra array is ever required.

## Approach

1. Return `a` unchanged when `len(a) < 2`.
2. Set `w = 1` and scan `i` from 1.
3. When `a[i] != a[w-1]`, write `a[w] = a[i]` and increment `w`.
4. Return `a[:w]`.

## Solution

```go
// Dedup removes adjacent duplicates from the sorted slice a in place.
//
// It returns a prefix of a's own array — no second array is allocated, and
// elements past the returned length are left as they were.
//
// Examples:
//
// 	Dedup([]int{1, 1, 2}) => []int{1, 2}
func Dedup(a []int) []int {
	if len(a) < 2 {
		return a
	}
	w := 1
	for i := 1; i < len(a); i++ {
		if a[i] != a[w-1] {
			a[w] = a[i]
			w++
		}
	}
	return a[:w]
}
```

## Walkthrough

Comparing against `a[w-1]` rather than `a[i-1]` is what makes runs longer than two collapse correctly — `a[i-1]` may already have been overwritten.

## Pitfalls

- Comparing `a[i] != a[i-1]`, which reads a slot the write cursor may have clobbered.
- Building the result with `append` into a fresh slice, which allocates.
- Starting `w` at 0, which drops the first element.
