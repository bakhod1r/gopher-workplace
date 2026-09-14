# Write A Field Without Panicking

## Intuition

Atomicity here is free: decide whether the write can succeed before touching anything, and a rejected call cannot possibly have left a mark.

## Approach

1. Return false when `off < 0` or `off+4 > len(b)`.
2. Call `binary.LittleEndian.PutUint32(b[off:], v)`.
3. Return true.

## Solution

```go
import "encoding/binary"

// PutUint32 stores v little-endian at byte offset off in b.
//
// It reports false and writes nothing when the four bytes do not fit — a
// partial write would corrupt the record.
//
// Examples:
//
// 	PutUint32(make([]byte, 8), 4, 7) => true
func PutUint32(b []byte, off int, v uint32) bool {
	if off < 0 || off+4 > len(b) {
		return false
	}
	binary.LittleEndian.PutUint32(b[off:], v)
	return true
}
```

## Walkthrough

A hand-rolled loop writing `b[off+i]` byte by byte fails the untouched-buffer test: it stores two bytes and then panics or stops, which is exactly the corruption the header patch must avoid.

## Pitfalls

- Writing bytes in a loop with a bounds check inside it, so a failure leaves a partial value.
- Using `off+4 >= len(b)`, which rejects a write that ends exactly at the buffer's end.
- Recovering from a panic instead of checking, which still leaves the partial write behind.
