# Read Bytes As Int32s

## Intuition

Nothing about the bytes changes; only the type through which they are read. The two preconditions are what make that reading well defined: enough bytes, and starting on a boundary the hardware accepts.

## Approach

1. Return `nil, true` for an empty slice.
2. Return `nil, false` when `len(b)%4 != 0`.
3. Take `unsafe.SliceData(b)` and reject it when its address is not a multiple of `unsafe.Alignof(int32(0))`.
4. Return `unsafe.Slice((*int32)(unsafe.Pointer(p)), len(b)/4), true`.

## Solution

```go
import "unsafe"

// Int32s reinterprets b as a slice of int32 without copying.
//
// It reports false when b's length is not a multiple of 4 or when its data
// pointer is not 4-byte aligned. The result shares b's storage.
//
// Examples:
//
// 	Int32s(make([]byte, 8)) => a 2-element []int32, true
func Int32s(b []byte) ([]int32, bool) {
	if len(b) == 0 {
		return nil, true
	}
	if len(b)%4 != 0 {
		return nil, false
	}
	p := unsafe.SliceData(b)
	if uintptr(unsafe.Pointer(p))%unsafe.Alignof(int32(0)) != 0 {
		return nil, false
	}
	return unsafe.Slice((*int32)(unsafe.Pointer(p)), len(b)/4), true
}
```

## Walkthrough

The length is divided by 4 because `unsafe.Slice`'s second argument counts elements — passing `len(b)` would build a slice four times longer than the memory behind it.

## Pitfalls

- Passing `len(b)` as the element count, which produces a slice that reads past the buffer.
- Skipping the alignment check because it happens to work on amd64.
- Using `&b[0]`, which panics on an empty slice — `unsafe.SliceData` does not.
