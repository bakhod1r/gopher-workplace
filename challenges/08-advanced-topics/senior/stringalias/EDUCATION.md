# The String Changes After The Buffer Is Reused

## Intuition

`unsafe.String(unsafe.SliceData(b), len(b))` produces a string header aimed at `b`'s array. No allocation, no copy — and no ownership. The caller of `Snapshot` is told it may keep the value, but the bytes belong to a buffer the decoder is about to overwrite.

## Approach

1. Convert with the ordinary conversion, which copies.

## Solution

```go
return string(b)
```

## Walkthrough

`string(b)` allocates an array of `len(b)` bytes and copies into it, so the result owns its storage and no later write to `b` can reach it. The aliasing test states this structurally: `unsafe.StringData(got)` must not equal `unsafe.SliceData(buf)`.

Both the empty and the nil case keep working — `string(nil)` and `string([]byte{})` are both `""` — and the conversion of an empty slice does not allocate, so the copy costs nothing where there is nothing to copy.

The zero-copy form is not wrong everywhere. Inside a function that only reads, during a window where the buffer provably does not change, `unsafe.String` avoids a copy per record and is the reason the decoder is fast. The bug is doing it at the API boundary, where the value outlives the guarantee.

## Pitfalls

- Keeping the zero-copy conversion and documenting "valid until the next Read"; callers that batch will not honour it.
- Using an aliased string as a map key — the key mutates in place and the map is corrupted with no write to the map at all.
- `unsafe.String(&b[0], len(b))` on an empty slice, which indexes past the end and panics; `unsafe.SliceData` is defined for empty slices.
