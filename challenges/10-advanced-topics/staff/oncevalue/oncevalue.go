// Package oncevalue — Gopher Workplace challenge.
package oncevalue

import "sync"

// Lazy computes a value on first use and caches it.
type Lazy struct {
	once sync.Once
	load func() (string, error)
	val  string
	err  error
}

// New returns a Lazy backed by load.
func New(load func() (string, error)) *Lazy {
	return &Lazy{load: load}
}

// Get returns the value produced by the loader, computing it at most
// once however many goroutines call concurrently.
//
// Both the value and the error are cached: a failing loader is not retried,
// so every caller sees the same outcome.
//
// Examples:
//
//	l := New(load); l.Get() twice => load ran once
func (l *Lazy) Get() (string, error) {
	panic("not implemented")
}
