# Do These Two Slices Touch The Same Memory

## Intuition

Each slice occupies a contiguous address range: it starts at its first element and ends `len * elementSize` bytes later. Two such ranges share memory exactly when they intersect, which is the ordinary half-open interval test.

## Approach

1. Return false at once if either slice is empty.
2. Compute each slice's start and end address.
3. Report `aStart < bEnd && bStart < aEnd`.

## Solution

```go
import "unsafe"

func Overlap(a, b []int) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	size := unsafe.Sizeof(a[0])
	aStart := uintptr(unsafe.Pointer(unsafe.SliceData(a)))
	bStart := uintptr(unsafe.Pointer(unsafe.SliceData(b)))
	aEnd := aStart + uintptr(len(a))*size
	bEnd := bStart + uintptr(len(b))*size
	return aStart < bEnd && bStart < aEnd
}
```

## Walkthrough

Comparing only the data pointers answers a narrower question — "do these start in the same place" — and reports false for `base[0:2]` against `base[1:3]`, which do overlap. The range form is what makes different offsets work.

`base[0:2]` and `base[2:4]` are adjacent, not overlapping: the first ends at the byte the second begins on, and the strict `<` on both sides is what keeps that case false. The test that writes a 9 through one slice and looks for it through the other checks the function against the physical truth rather than against a restatement of its own formula.

The `uintptr` values are used for comparison only and never stored or converted back to a pointer, which is what keeps this use of `unsafe` sound — a `uintptr` is a plain integer and does not keep anything alive.

## Pitfalls

- Comparing `&a[0] == &b[0]`, which misses every overlap at a different offset.
- Using `len` as the byte span; for `[]int` the range is eight times longer than the element count.
- Holding a `uintptr` across a call that can move or free the object — compute, compare, discard.
