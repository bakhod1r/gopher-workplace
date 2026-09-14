# Read A Field Through Its Offset

## Intuition

`Tag` is one byte, but `N` needs 8-byte alignment, so seven bytes of padding sit between them. Only the compiler knows that, and `Offsetof` is how you ask.

## Approach

1. Take `unsafe.Pointer(p)` as the struct's base address.
2. Advance by `unsafe.Offsetof(Record{}.N)` with `unsafe.Add`.
3. Convert the result to `*uint64`.

## Solution

```go
import "unsafe"

// Record is a fixed layout the decoder knows by offset.
type Record struct {
	Tag  byte
	N    uint64
	Name string
}

// Counter returns a pointer to the N field of the record, reached by
// pointer arithmetic rather than by field selection.
//
// The offset is a compile-time constant, so the result is the same address
// &p.N would give — this is the shape a generated decoder uses when the
// field is chosen at runtime.
//
// Examples:
//
// 	*Counter(&r) = 5 sets r.N to 5
func Counter(p *Record) *uint64 {
	return (*uint64)(unsafe.Add(unsafe.Pointer(p), unsafe.Offsetof(Record{}.N)))
}
```

## Walkthrough

`Sizeof(Record{}.Tag)` is 1 and `Offsetof(Record{}.N)` is 8; the buggy version lands seven bytes early, so an 8-byte write covers the padding plus the first seven bytes of `N` and leaves its top byte untouched.

## Pitfalls

- Adding up the sizes of the preceding fields instead of asking for the offset.
- Doing the arithmetic on a `uintptr` held in a variable, which the garbage collector does not track.
- Assuming the layout of one architecture carries to another — `Offsetof` recomputes, a hard-coded number does not.
