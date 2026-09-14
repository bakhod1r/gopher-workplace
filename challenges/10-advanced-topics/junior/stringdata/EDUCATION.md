# Which Strings Actually Share Their Bytes

## Intuition

Sharing is a property of the header, not of the characters. Two strings that read the same may sit in different allocations, and two strings in the same allocation may cover different extents of it. So the question has two halves: same starting address, same length.

## Approach

1. Compare `unsafe.StringData(a)` with `unsafe.StringData(b)`.
2. Compare the lengths.

## Solution

```go
import "unsafe"

func ShareBytes(a, b string) bool {
	return unsafe.StringData(a) == unsafe.StringData(b) && len(a) == len(b)
}
```

## Walkthrough

`s[:4]` keeps the original data pointer and shortens the length, so the pointer test alone would call a prefix "the same bytes" — the length check is what makes the answer mean what the doc comment says.

The conversion case is the one worth remembering. `string(b)` allocates a fresh array and copies, so two conversions of one `[]byte` give two different pointers; `unsafe.String(unsafe.SliceData(b), len(b))` gives a string over `b`'s own array, with no copy and no protection: write to `b` afterwards and the "immutable" string changes.

Comparing strings with `==` compares contents, never storage. That is the operator you want almost always; `StringData` is for the rare question of who owns the memory.

## Pitfalls

- Using `unsafe.String` to skip a copy and then keeping the string after the buffer is reused.
- Expecting `==` on strings to answer identity; it answers equality, and Go gives no identity operator for strings.
- Reading `unsafe.StringData` of an empty string and expecting a meaningful pointer; for an empty string it is unspecified.
