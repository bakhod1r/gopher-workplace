// Package registryrwbug — Gopher Workplace challenge.
package registryrwbug

import (
	"errors"
	"slices"
	"sync"
)

var (
	// ErrDuplicate is returned by Register when the name is taken.
	ErrDuplicate = errors.New("registryrwbug: name already registered")
	// ErrNotFound is returned by Encode for an unregistered name.
	ErrNotFound = errors.New("registryrwbug: no such codec")
)

// Codec is a named implementation resolved per request.
type Codec interface {
	Encode(s string) string
}

// CodecFunc adapts a function to Codec.
type CodecFunc func(string) string

// Encode implements Codec.
func (f CodecFunc) Encode(s string) string { return f(s) }

// Registry maps names to codecs.
//
// The traffic is wildly asymmetric: a few dozen writes at start-up, and a lookup
// on every request from every goroutine for the rest of the process's life. That
// is the exact shape sync.RWMutex exists for — any number of readers at once, a
// writer alone — and it only pays off if the read path actually takes the read
// lock.
type Registry struct {
	mu     sync.RWMutex
	codecs map[string]Codec

	// hook, when set, is called from inside Lookup while the lock is held. It
	// is instrumentation: it lets a test observe how many lookups are inside
	// the critical section at the same time.
	hookMu sync.Mutex
	hook   func()
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{codecs: make(map[string]Codec)}
}

// SetLookupHook installs fn, called from inside Lookup while the lock is held.
// Pass nil to remove it.
func (r *Registry) SetLookupHook(fn func()) {
	r.hookMu.Lock()
	defer r.hookMu.Unlock()
	r.hook = fn
}

func (r *Registry) lookupHook() func() {
	r.hookMu.Lock()
	defer r.hookMu.Unlock()
	return r.hook
}

// Register adds c under name.
func (r *Registry) Register(name string, c Codec) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.codecs[name]; ok {
		return ErrDuplicate
	}
	r.codecs[name] = c
	return nil
}

// Unregister removes name and reports whether it was there.
func (r *Registry) Unregister(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.codecs[name]; !ok {
		return false
	}
	delete(r.codecs, name)
	return true
}

// Len reports how many codecs are registered.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.codecs)
}

// Names returns every registered name, sorted.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.codecs))
	for name := range r.codecs {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Encode resolves name and encodes s with it.
func (r *Registry) Encode(name, s string) (string, error) {
	c, ok := r.Lookup(name)
	if !ok {
		return "", ErrNotFound
	}
	return c.Encode(s), nil
}

// CHANGE CODE BELOW THIS LINE

// Lookup returns the codec registered under name.
//
// This is the request path, and it only reads. Many goroutines must be able to
// run it at the same time: a lookup that excludes other lookups turns the
// registry into a global serialisation point that every request in the process
// has to queue behind, however cheap each individual read is.
//
// Examples:
//
//	r.Lookup("gzip")    => the codec, true
//	r.Lookup("brotli")  => nil, false
//	// and, with 8 goroutines calling it: all 8 can be inside it at once.
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if fn := r.lookupHook(); fn != nil {
		fn()
	}
	c, ok := r.codecs[name]
	return c, ok
}

// CHANGE CODE ABOVE THIS LINE
