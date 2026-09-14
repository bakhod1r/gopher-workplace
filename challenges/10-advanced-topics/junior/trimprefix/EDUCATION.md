# Cut The Prefix Without Copying

## Intuition

Removing a prefix is not an edit to the data — it is a change of where the view starts. Move the start forward and the bytes stay where they are.

## Approach

1. If `len(prefix) > len(b)`, no match is possible; return `b`.
2. Compare `b[:len(prefix)]` with `prefix` using `bytes.Equal`.
3. On a match return `b[len(prefix):]`, otherwise `b`.

## Solution

```go
import "bytes"

// TrimPrefix returns b with prefix removed from the front, if present.
//
// The result is a view into b — no bytes are copied. When prefix does not
// match, b is returned unchanged.
//
// Examples:
//
// 	TrimPrefix([]byte("id=7"), []byte("id=")) => []byte("7")
func TrimPrefix(b, prefix []byte) []byte {
	if len(prefix) <= len(b) && bytes.Equal(b[:len(prefix)], prefix) {
		return b[len(prefix):]
	}
	return b
}
```

## Walkthrough

An empty prefix matches trivially and `b[0:]` is `b`, so the empty case needs no special branch.

## Pitfalls

- Slicing before the length check, which panics when the prefix is longer.
- Building the result with `append(nil, ...)`, which copies and allocates.
- Comparing with `==`, which slices do not support.
