# Append Without Stomping The Caller

## Intuition

`append` is only safe in place when you own the capacity. If you cannot know that, buy your own array first — then the append has nothing to collide with.

## Approach

1. `make` a slice of length `len(dst)` and capacity `len(dst)+1`.
2. `copy` `dst` into it.
3. `append` `v` and return the result.

## Solution

```go
// AppendCopy returns dst with v appended, never writing into dst's spare
// capacity.
//
// The caller may hold other slices over the same array, so an append that
// lands in existing capacity would silently overwrite their elements.
//
// Examples:
//
// 	AppendCopy(make([]int, 1, 8), 5) => []int{0, 5}, on a fresh array
func AppendCopy(dst []int, v int) []int {
	out := make([]int, len(dst), len(dst)+1)
	copy(out, dst)
	return append(out, v)
}
```

## Walkthrough

Sizing capacity to exactly `len(dst)+1` means the final `append` fits without a second growth, so the whole call is one allocation.

## Pitfalls

- Returning `append(dst, v)`, which reuses spare capacity and overwrites a neighbour's element.
- Using `dst[:len(dst):len(dst)]` — a correct fix, but it still allocates on every call and is easy to write wrong.
- Copying into a slice of length 0, which copies nothing because `copy` stops at the shorter length.
