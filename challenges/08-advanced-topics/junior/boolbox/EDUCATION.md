# A Pointer To A Fresh Bool

## Intuition

Go has no address-of-a-literal, but a parameter is a real variable holding a copy of the argument — so `&v` is exactly the fresh cell you want.

## Approach

1. Return `&v`.

## Solution

```go
// BoolPtr returns a pointer to a new variable holding v.
//
// Each call returns a distinct pointer, so callers can store per-item
// settings without sharing one variable.
//
// Examples:
//
// 	p := BoolPtr(true); *p => true
func BoolPtr(v bool) *bool {
	return &v
}
```

## Walkthrough

Because the escape analysis sees the address leave the function, each call heap-allocates its own `v` — which is why two calls never return the same pointer.

## Pitfalls

- Returning the address of a package-level variable, which every caller then shares.
- Worrying that `&v` dangles after the return; Go moves the variable to the heap instead.
- Writing `p := new(bool); *p = v` — correct, but the direct form says the same thing.
