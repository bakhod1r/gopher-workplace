# What A Pool Of Slices Costs

## Intuition

A `sync.Pool` stores `any`. Values that do not fit in a pointer get copied to the heap on the way in — so pooling a slice by value allocates on every return, cancelling out the allocation the pool was meant to save.

## Approach

1. Make the pool's `New` return a `*[]byte`.
2. Get and assert to `*[]byte`.
3. Append into `(*p)[:0]`, build the string, and `Put` the pointer back.

## Solution

```go
import (
	"strconv"
	"sync"
)

var pool = sync.Pool{New: func() any {
	b := make([]byte, 0, 32)
	return &b
}}

// Format renders n in decimal using a scratch buffer from a pool.
//
// The pool holds pointers so that returning a buffer to it does not itself
// allocate.
//
// Examples:
//
// 	Format(1234) => "1234"
func Format(n int) string {
	p := pool.Get().(*[]byte)
	*p = strconv.AppendInt((*p)[:0], int64(n), 10)
	s := string(*p)
	pool.Put(p)
	return s
}
```

## Walkthrough

The buggy version allocates twice per call: once for the result string, once for the box `Put` needs. Only the second one disappears — the string is genuinely new memory and must be paid for.

## Pitfalls

- Putting the slice back by value and assuming the pool is free.
- Forgetting `[:0]`, which appends onto the previous call's digits.
- Storing the result of `unsafe.String` over the pooled buffer, which the next borrower would overwrite.
