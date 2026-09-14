// Package futurevalue — Gopher Workplace challenge.
package futurevalue

import "sync"

// Future is a value that is not there yet. A producer settles it exactly once
// with Resolve; any number of consumers read it with Get.
//
// Use New to build one. The channel is what makes Get block: a receive on an
// open channel waits, and a receive on a closed one returns immediately.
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

// Resolve settles f with v and wakes every waiting Get. The first call wins:
// later calls are ignored and must not panic.
//
// Examples:
//
//	f := New[int]()
//	f.Resolve(7)
//	f.Resolve(9)  // ignored
//	f.Get()       // 7
func (f *Future[T]) Resolve(v T) {
	// TODO(candidate): the first call records the value and closes the completion
	// channel; later calls do nothing. The once field is there for exactly that.
	panic("not implemented")
}

// Get blocks until f is resolved, then returns the value. Every call returns the
// same value, and calling Get after the future has settled returns immediately.
//
// Examples:
//
//	f := New[string]()
//	go func() { f.Resolve("ok") }()
//	f.Get()  // "ok" once the producer resolves
//	f.Get()  // "ok" again, no waiting
func (f *Future[T]) Get() T {
	// TODO(candidate): wait for the completion channel, then return the value.
	panic("not implemented")
}
