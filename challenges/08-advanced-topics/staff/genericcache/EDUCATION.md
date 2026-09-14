# A Typed Pool That Hands Back Clean Values

## Intuition

The safe place for a reset is where the object is handed out, because that is the one code path every borrower goes through. Resetting on return depends on every future caller remembering.

## Approach

1. `p.inner.Get().(*T)` — `New` guarantees the dynamic type.
2. Declare `var zero T` and assign it through the pointer.
3. Return the pointer.

## Solution

```go
import "sync"

// Pool is a typed free list built on sync.Pool.
type Pool[T any] struct {
	inner sync.Pool
}

// NewPool returns a pool of *T.
func NewPool[T any]() *Pool[T] {
	return &Pool[T]{inner: sync.Pool{New: func() any { return new(T) }}}
}

// Put returns v to the pool.
func (p *Pool[T]) Put(v *T) {
	if v != nil {
		p.inner.Put(v)
	}
}

// Get borrows a *T from the pool, zeroed.
//
// Put returns one for reuse. A borrower always receives the zero value of T,
// whatever the previous borrower left behind.
//
// Examples:
//
// 	p := NewPool[Buf](); b := p.Get(); *b is the zero Buf
func (p *Pool[T]) Get() *T {
	v := p.inner.Get().(*T)
	var zero T
	*v = zero
	return v
}
```

## Walkthrough

Assigning `*v = zero` reuses the allocation the pool already holds, so the reset costs a memclr rather than the `new(T)` it replaces.

## Pitfalls

- Resetting in `Put`, which an early return or a panic skips.
- Returning `new(T)` on a miss instead of letting `New` do it, which bypasses the pool.
- Using reflection to zero the value when the type parameter already gives it for free.
