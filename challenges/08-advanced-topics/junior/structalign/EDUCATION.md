# A Struct Is Wider Than Its Fields

## Intuition

A struct's layout is decided entirely at compile time by two rules: each field starts at an offset that satisfies its own alignment, and the struct's size is a multiple of the struct's alignment. `Flag` takes one byte at offset 0; `Count` needs an 8-byte boundary, so it starts at offset 8, and the total rounds to 16.

## Approach

1. Declare a `Record` value.
2. Return `unsafe.Sizeof`, `unsafe.Alignof` and `unsafe.Offsetof` of it.

## Solution

```go
import "unsafe"

func Layout() (size, align, countOffset uintptr) {
	var r Record
	return unsafe.Sizeof(r), unsafe.Alignof(r), unsafe.Offsetof(r.Count)
}
```

## Walkthrough

None of these calls touches memory: the compiler replaces each with a constant, so declaring `r` costs nothing. The size rule is what makes the trailing padding necessary — in a `[]Record`, element 1 starts at byte 16, and if the size were 9 that element's `Count` would land on an odd address.

Swapping the field order to `Count` then `Flag` gives the same size here, because the trailing padding replaces the leading padding. The saving appears when several narrow fields can share one gap: three `byte` fields after an `int64` cost nothing extra, while alternating them with wide fields costs seven bytes each.

## Pitfalls

- Hard-coding 16 and 8 — correct on amd64/arm64, wrong on a 32-bit build where `Alignof(int64)` can be 4.
- Using `unsafe.Sizeof` on a slice or string expecting the data size; it returns the header size, 24 and 16 bytes.
- Assuming field order in the source is irrelevant to memory use; it is the one lever you have.
