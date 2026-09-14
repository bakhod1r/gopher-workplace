// Package genericcache — Gopher Workplace challenge.
package genericcache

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
//	p := NewPool[Buf](); b := p.Get(); *b is the zero Buf
func (p *Pool[T]) Get() *T {
	panic("not implemented")
}
