// Package futuredone — Gopher Workplace challenge.
package futuredone

import "sync"

// Future is a value settled once by a producer and read by any number of
// consumers. Alongside the blocking Get it offers two non-blocking reads,
// IsDone and TryGet, for callers that must never wait.
//
// Use New to build one.
type Future[T any] struct {
	once sync.Once
	done chan struct{}
	val  T
}

// New returns an unresolved Future.
func New[T any]() *Future[T] {
	// TODO(candidate): build a Future with a completion channel ready to be closed.
	panic("not implemented")
}

// Resolve settles f with v and wakes every waiting Get. Only the first call
// settles the future; later calls are ignored and must not panic.
func (f *Future[T]) Resolve(v T) {
	// TODO(candidate): the first call records the value and closes the completion
	// channel; later calls do nothing.
	panic("not implemented")
}

// Get blocks until f is resolved, then returns the value.
func (f *Future[T]) Get() T {
	// TODO(candidate): wait for the completion channel, then return the value.
	panic("not implemented")
}

// IsDone reports whether f has been resolved. It never blocks, whatever the
// state of the future.
//
// Examples:
//
//	f := New[int]()
//	f.IsDone()  // false
//	f.Resolve(3)
//	f.IsDone()  // true
func (f *Future[T]) IsDone() bool {
	// TODO(candidate): peek at the completion channel without waiting for it.
	panic("not implemented")
}

// TryGet returns the value and true if f is already resolved, and the zero value
// and false otherwise. Like IsDone, it never blocks.
//
// Examples:
//
//	f := New[string]()
//	f.TryGet()      // "", false
//	f.Resolve("ok")
//	f.TryGet()      // "ok", true
func (f *Future[T]) TryGet() (T, bool) {
	// TODO(candidate): same non-blocking peek; return the value only when settled.
	panic("not implemented")
}
