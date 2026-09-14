# Walk A Slice In Fixed Blocks

## Intuition

Chunking is a pair of moving indices, not a data transformation. The elements never move, so the only thing to get right is where each window stops.

## Approach

1. Return immediately when `size < 1` or `fn == nil`.
2. Loop `i` from 0 by `size` while `i < len(a)`.
3. Clamp `j := i+size` to `len(a)` and call `fn(a[i:j])`.

## Solution

```go
// Each calls fn with successive sub-slices of a, each of length size
// except possibly the last.
//
// The chunks are views into a — nothing is copied and nothing is allocated.
// A size below 1 or a nil fn makes Each do nothing.
//
// Examples:
//
// 	Each([]int{1, 2, 3}, 2, print) => [1 2], [3]
func Each(a []int, size int, fn func(chunk []int)) {
	if size < 1 || fn == nil {
		return
	}
	for i := 0; i < len(a); i += size {
		j := i + size
		if j > len(a) {
			j = len(a)
		}
		fn(a[i:j])
	}
}
```

## Walkthrough

An exact multiple ends with `i == len(a)`, which fails the loop condition — so there is no empty final chunk to special-case.

## Pitfalls

- Not clamping `j`, which panics on the last chunk whenever the length is not a multiple.
- Allowing `size <= 0`, which never advances `i` and hangs.
- Copying each chunk before calling `fn`, which is the allocation the design exists to avoid.
