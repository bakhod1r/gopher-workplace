# Ask The Compiler How Big

## Intuition

Layout is decided at compile time, so the size is available at compile time too. `Sizeof` is that number — an expression the compiler folds to a constant.

## Approach

1. Return `unsafe.Sizeof(Small{})` for the first result.
2. Return `unsafe.Sizeof(Big{})` for the second.

## Solution

```go
import "unsafe"

// Small holds two bytes.
type Small struct {
	A byte
	B byte
}

// Big holds a byte and a 64-bit counter.
type Big struct {
	A byte
	N uint64
}

// Sizes reports unsafe.Sizeof for the two package types.
//
// Sizeof is a compile-time constant: it is the number of bytes the type
// occupies, padding included, not the size of anything it points at.
//
// Examples:
//
// 	small is unsafe.Sizeof(Small{})
func Sizes() (small, big uintptr) {
	return unsafe.Sizeof(Small{}), unsafe.Sizeof(Big{})
}
```

## Walkthrough

`Big` is `byte`, 7 bytes of padding, then the `uint64`: 16 bytes for 9 bytes of data. `Small` needs no padding because both fields have alignment 1.

## Pitfalls

- Adding the field sizes by hand and forgetting padding.
- Passing a type name instead of a value — `Sizeof` needs an expression.
- Believing Sizeof of a slice grows with its length; it is always the 3-word header.
