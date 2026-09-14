// Package registryallocbug — Gopher Workplace challenge.
package registryallocbug

import (
	"errors"
	"slices"
	"sync"
)

var (
	// ErrDuplicate is returned by Register when the name is taken.
	ErrDuplicate = errors.New("registryallocbug: name already registered")
	// ErrNotFound is returned by Encode for a name nothing is registered under.
	ErrNotFound = errors.New("registryallocbug: no such codec")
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
// Registration happens a few dozen times at start-up. Lookup happens on every
// request, from every goroutine, for the life of the process — so lookup is the
// only path whose cost matters, and its cost must not depend on how many codecs
// are registered.
type Registry struct {
	mu     sync.RWMutex
	codecs map[string]Codec
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{codecs: make(map[string]Codec)}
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

// Len reports how many codecs are registered.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.codecs)
}

// Names returns every registered name in sorted order. It is for help text,
// error messages and admin pages — human-facing, rare, and allowed to allocate.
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
// This is the request path: it runs on every call, so it must cost the same
// whether the registry holds four codecs or four hundred, and it must not
// allocate. Building anything per lookup — a slice, a sorted copy, a map — puts
// the size of the registry into the latency of every request.
//
// Examples:
//
//	r.Lookup("gzip")    => the codec, true
//	r.Lookup("brotli")  => nil, false
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := r.sortedNamesLocked()
	i, found := slices.BinarySearch(names, name)
	if !found {
		return nil, false
	}
	return r.codecs[names[i]], true
}

// sortedNamesLocked returns the registered names in sorted order. The caller
// holds at least the read lock.
func (r *Registry) sortedNamesLocked() []string {
	names := make([]string, 0, len(r.codecs))
	for name := range r.codecs {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// CHANGE CODE ABOVE THIS LINE
