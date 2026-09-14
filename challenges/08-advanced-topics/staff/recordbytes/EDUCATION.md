# A Byte View Over A Struct

## Intuition

A struct is already a contiguous block of bytes. Serialising it is not a transformation but a change of the type through which the same block is read.

## Approach

1. Return nil when `p` is nil.
2. Convert `p` to `unsafe.Pointer`, then to `*byte`.
3. Return `unsafe.Slice(ptr, unsafe.Sizeof(*p))`.

## Solution

```go
import "unsafe"

// Header is a fixed-layout record with no pointer fields, so viewing it
// as bytes does not hide anything from the garbage collector.
type Header struct {
	Magic   uint32
	Version uint16
	Flags   uint16
	Length  uint64
}

// Bytes returns a view of the header's memory as bytes.
//
// The result aliases the struct — writes through it change the fields. The
// length is the struct's full size, padding included.
//
// Examples:
//
// 	len(Bytes(&h)) == unsafe.Sizeof(Header{})
func Bytes(p *Header) []byte {
	if p == nil {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
}
```

## Walkthrough

`Header`'s fields are laid out 4, 2, 2, 8 — the `uint64` lands at offset 8 with no padding, which is why the size is exactly 16 and the view matches the wire format byte for byte.

## Pitfalls

- Doing this to a struct that contains pointers, slices, or strings, which hides references from the collector and makes the bytes meaningless on another machine.
- Using the field count instead of the byte size as the length.
- Assuming the byte order is the file's — this is the machine's native order, which is why the test uses `binary.NativeEndian`.
