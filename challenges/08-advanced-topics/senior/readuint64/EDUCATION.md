# Decode A Field At An Offset

## Intuition

The decoder's job is to say "this does not fit" as often as it says "here is the number". Both are ordinary results, so both leave through the return.

## Approach

1. Return `0, false` when `off < 0` or `off+8 > len(b)`.
2. Return `binary.LittleEndian.Uint64(b[off:]), true`.

## Solution

```go
import "encoding/binary"

// Uint64At reads the little-endian uint64 stored at byte offset off.
//
// It reports false rather than reading out of range. The read does not
// allocate and does not copy the eight bytes into a temporary.
//
// Examples:
//
// 	Uint64At(buf, 0) => the first 8 bytes as a uint64, true
func Uint64At(b []byte, off int) (uint64, bool) {
	if off < 0 || off+8 > len(b) {
		return 0, false
	}
	return binary.LittleEndian.Uint64(b[off:]), true
}
```

## Walkthrough

Checking `off < 0` first matters: with a large negative `off`, `off+8` is still negative and would pass a lone `> len(b)` test, then panic on the slice.

## Pitfalls

- Writing `off+8 >= len(b)`, which rejects the last valid field.
- Assembling the value with eight shifts and getting the byte order backwards.
- Copying into a `[8]byte` first, which is extra work and can allocate if it escapes.
