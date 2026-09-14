# Two Pointers, One Variable

## Intuition

A pointer is an address. Asking whether two pointers name the same variable is asking whether the addresses match, and `==` already answers that.

## Approach

1. Return `a == b`.

## Solution

```go
// Same reports whether a and b point at the same variable.
//
// Comparing the pointers compares addresses, not the values stored there.
// Two nil pointers are the same; a nil and a non-nil are not.
//
// Examples:
//
// 	x := 1; Same(&x, &x) => true
func Same(a, b *int) bool {
	return a == b
}
```

## Walkthrough

Both nil pointers hold the same zero address, so `nil == nil` is true without any special case.

## Pitfalls

- Comparing `*a == *b`, which is true for distinct variables holding equal values and panics on nil.
- Adding nil guards that then dereference anyway.
