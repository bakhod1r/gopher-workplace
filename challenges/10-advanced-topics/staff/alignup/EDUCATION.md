# Round Up To An Alignment

## Intuition

For a power of two, the low bits are exactly the distance past the previous boundary. Adding `align-1` guarantees you have crossed the next boundary, and clearing those low bits snaps back to it.

## Approach

1. Reject `align == 0` and any `align` with more than one bit set.
2. Set `mask := align - 1` and reject `n > ^uintptr(0) - mask`.
3. Return `(n + mask) &^ mask, true`.

## Solution

```go
// AlignUp rounds n up to the next multiple of align.
//
// align must be a power of two. The result reports false rather than
// wrapping when the rounded value would overflow uintptr.
//
// Examples:
//
// 	AlignUp(9, 8) => 16, true
func AlignUp(n, align uintptr) (uintptr, bool) {
	if align == 0 || align&(align-1) != 0 {
		return 0, false
	}
	mask := align - 1
	if n > ^uintptr(0)-mask {
		return 0, false
	}
	return (n + mask) &^ mask, true
}
```

## Walkthrough

The overflow test is written as `n > max - mask` rather than `n + mask < n`, because the second form has to overflow first to detect the overflow — which is the bug the allocator hit.

## Pitfalls

- Forgetting that 0 passes `a & (a-1) == 0` and dividing by it later.
- Using `(n/align + 1) * align`, which is a division on the hot path and is wrong for an already-aligned `n`.
- Detecting the overflow after performing the addition, by which point the value has already wrapped.
