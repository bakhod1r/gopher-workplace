# A Byte View Over A Struct

**Level:** staff
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A writer streams fixed-layout headers to a file. Encoding each field individually into a scratch buffer is four calls and a copy for a struct whose memory is already exactly the bytes that need to go out.

## Task

Implement [recordbytes.go](recordbytes.go):

1. Return a `[]byte` view over the memory of `*p`, of length `unsafe.Sizeof(*p)`.
2. Writes through the result must change the struct's fields.
3. Return nil for a nil pointer, and do not allocate.

Replace the stub body in [recordbytes.go](recordbytes.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  len(Bytes(&h))
Output: 16
```

_Explanation:_ 4+2+2+8, no padding needed.

**Example 2:**

```
Input:  PutUint64(b[8:], 42)
Output: h.Length == 42
```

_Explanation:_ The view aliases the struct.

**Example 3:**

```
Input:  Bytes(nil)
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **unsafe.Slice over a struct** | A typed pointer plus a byte count gives a view with no copy. |
| 2 | **Sizeof includes padding** | The view covers the struct's real footprint, which is what a file layout must match. |
| 3 | **Pointer-free structs** | Viewing a struct that contains pointers as bytes would hide them from the collector — this one has none. |

## Hint

`unsafe.Slice` wants a `*byte` and an element count; for a byte view the count is the size in bytes.

## Validate

```bash
make verify
```
