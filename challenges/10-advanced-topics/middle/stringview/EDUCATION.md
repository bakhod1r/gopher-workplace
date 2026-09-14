# A String Over Existing Bytes

## Intuition

A string and a byte slice have the same bytes in memory — the string just carries one fewer word in its header. Building that header directly skips the copy the conversion would do.

## Approach

1. Take the data pointer with `unsafe.SliceData(b)`.
2. Return `unsafe.String(ptr, len(b))`.

## Solution

```go
import "unsafe"

// View returns a string sharing b's bytes, with no copy.
//
// The result is only valid while b is not modified — mutating b after the
// call changes the string, which strings are not supposed to allow.
//
// Examples:
//
// 	View([]byte("hi")) => "hi", sharing storage
func View(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}
```

## Walkthrough

`unsafe.String` with length 0 returns the empty string regardless of the pointer, so nil and empty inputs need no branch.

## Pitfalls

- Returning `string(b)`, which is correct but copies — the test measures it.
- Using `&b[0]`, which panics on an empty slice.
- Keeping the string alive past the point where `b` is reused, which silently changes its contents.
