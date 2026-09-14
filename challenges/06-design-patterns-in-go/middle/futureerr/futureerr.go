// Package futureerr — Gopher Workplace challenge.
package futureerr

import (
	"errors"
	"sync"
)

// ErrNotReady is returned by TryGet when the future has not resolved yet.
var ErrNotReady = errors.New("futureerr: not ready")

// Future is the read side of a computation that is already running somewhere
// else. It carries a value and an error together: real work fails, and a future
// that can only carry a value forces the failure to be smuggled through the zero
// value.
//
// A Future resolves exactly once. Every Get after that returns the same pair.
type Future[T any] struct {
	// once guards the single resolution: Resolve is the only writer of val and
	// err, and it writes them before closing done.
	once sync.Once
	done chan struct{}
	val  T
	err  error
}

// Promise is the write side of the same computation: whoever holds it is
// responsible for resolving the future exactly once.
type Promise[T any] struct {
	f *Future[T]
}

// New returns a linked promise and future. The future is unresolved until the
// promise is resolved.
func New[T any]() (*Promise[T], *Future[T]) {
	f := &Future[T]{done: make(chan struct{})}
	return &Promise[T]{f: f}, f
}

// Resolve settles the future with val and err, and reports whether it did the
// settling. A second Resolve changes nothing and returns false — losing a race
// is not an error, it just means somebody else got there first.
//
// Examples:
//
//	p.Resolve("ok", nil)                => true
//	p.Resolve("later", errors.New("x")) => false, and Get still returns ("ok", nil)
func (p *Promise[T]) Resolve(val T, err error) bool {
	// TODO(candidate): settle the future once, then release everyone blocked in Get.
	panic("not implemented")
}

// Get blocks until the future resolves and returns the value and the error it
// was resolved with. It is safe to call from many goroutines and any number of
// times; every call sees the same pair.
//
// Examples:
//
//	p.Resolve(7, nil); f.Get()  => 7, nil
//	p.Resolve(0, errFail); f.Get() => 0, errFail
func (f *Future[T]) Get() (T, error) {
	// TODO(candidate): wait for the resolution, then report it.
	panic("not implemented")
}

// TryGet reports the resolution without blocking. While the future is still
// running it returns the zero value and ErrNotReady; once resolved it returns
// exactly what Get would.
//
// Examples:
//
//	f.TryGet()                 => 0, ErrNotReady
//	p.Resolve(7, nil); f.TryGet() => 7, nil
func (f *Future[T]) TryGet() (T, error) {
	// TODO(candidate): report the resolution only if it has already happened.
	panic("not implemented")
}

// Done reports whether the future has resolved. It never blocks.
func (f *Future[T]) Done() bool {
	// TODO(candidate): check the resolution without waiting for it.
	panic("not implemented")
}

// Go runs fn in its own goroutine and returns a future for its result. It is the
// common case: the caller does not want the promise, only the future.
//
// Examples:
//
//	f := Go(func() (int, error) { return 7, nil })
//	f.Get()  => 7, nil
func Go[T any](fn func() (T, error)) *Future[T] {
	// TODO(candidate): start fn in the background and hand back its future.
	panic("not implemented")
}
