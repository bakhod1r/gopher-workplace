# Make A Slice That Looks Into An Existing Array

## Intuition

A slice is three words: a data pointer, a length, and a capacity. `unsafe.Slice` lets you assemble those three words yourself around memory the runtime already owns. Nothing is allocated and nothing is copied — you are describing bytes that are already there.

Because you supply the length, the bounds check that normally protects you is your responsibility. Every guard in this function exists so the described region stays inside the array.

## Approach

1. Reject a nil array pointer and any `n` outside `1..len(*a)`.
2. Take `&a[0]`, the address of the first element.
3. Return `unsafe.Slice(&a[0], n)`.

## Solution

```go
import "unsafe"

// View returns a []int64 of length n over the storage of the array a,
// starting at a[0].
//
// The result is a view, not a copy: writing through it changes a.
//
// A nil a, an n below 1, or an n larger than the array reports nil.
//
// Examples:
//
// 	View(&[4]int64{1, 2, 3, 4}, 2) => []int64{1, 2}
func View(a *[4]int64, n int) []int64 {
	if a == nil || n < 1 || n > len(a) {
		return nil
	}
	return unsafe.Slice(&a[0], n)
}
```

## Walkthrough

For `a := [4]int64{1,2,3,4}` and `n == 2`, the result's data pointer is `&a[0]`, its length is 2 and its capacity is 2. `unsafe.SliceData(v) == &a[0]` holds, so `v[1] = 9` stores into `a[1]`.

Note the capacity: `unsafe.Slice` never invents spare room. `append(v, x)` on a full view allocates a fresh array and silently stops aliasing `a`, which is exactly why the capacity is not the array length.

## Pitfalls

- Passing an `n` greater than the array length — the slice header is built without complaint and every read past the end is out-of-bounds memory access.
- Assuming `append` keeps the aliasing: once the capacity is exceeded, the result is a new array and the connection to `a` is gone.
- Keeping the view alive after the array it points into has gone out of scope in C-style code; in Go the pointer keeps the array alive, but the aliasing still surprises callers who expected a copy.
