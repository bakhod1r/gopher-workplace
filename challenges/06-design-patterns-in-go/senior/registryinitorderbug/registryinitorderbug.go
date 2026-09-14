// Package registryinitorderbug — Gopher Workplace challenge.
package registryinitorderbug

import (
	"errors"
	"slices"
	"sync"
)

var (
	// ErrDuplicate is returned by Register when the name is taken.
	ErrDuplicate = errors.New("registryinitorderbug: name already registered")
	// ErrNotFound is returned by Encode when the name resolves to nothing.
	ErrNotFound = errors.New("registryinitorderbug: no codec available")
)

// Codec is a named implementation registered at start-up.
type Codec interface {
	Encode(s string) string
}

// CodecFunc adapts a function to Codec.
type CodecFunc func(string) string

// Encode implements Codec.
func (f CodecFunc) Encode(s string) string { return f(s) }

// Registry maps names to codecs.
//
// It is filled from package `init` functions spread across several files and
// several packages — the usual plug-in shape, where each implementation
// registers itself in its own file. Go does not promise an order for those: it
// is derived from the import graph and from file names, and it changes when a
// file is renamed or an import is added.
//
// So a registry must never require that one registration happen before another.
type Registry struct {
	mu           sync.RWMutex
	codecs       map[string]Codec
	fallback     Codec
	fallbackName string
}

// New returns an empty registry with no fallback.
func New() *Registry {
	return &Registry{codecs: make(map[string]Codec)}
}

// Register adds c under name, in whatever order the init functions happen to run.
func (r *Registry) Register(name string, c Codec) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.codecs[name]; ok {
		return ErrDuplicate
	}
	r.codecs[name] = c
	return nil
}

// Lookup returns the codec registered under name.
func (r *Registry) Lookup(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.codecs[name]
	return c, ok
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

// FallbackName reports the name the fallback was configured with.
func (r *Registry) FallbackName() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.fallbackName
}

// Get returns the codec for name, or the fallback when name is not registered.
// It reports whether it found anything at all.
func (r *Registry) Get(name string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if c, ok := r.codecs[name]; ok {
		return c, true
	}
	return r.resolveFallbackLocked()
}

// Encode encodes s with the codec for name, or with the fallback.
func (r *Registry) Encode(name, s string) (string, error) {
	c, ok := r.Get(name)
	if !ok {
		return "", ErrNotFound
	}
	return c.Encode(s), nil
}

// CHANGE CODE BELOW THIS LINE

// SetFallback names the codec to use for anything that is not registered.
//
// It is called from an init function like everything else, so the codec it names
// may not have registered yet — and may register from a file that runs later
// today and earlier tomorrow. Naming a codec that never registers is allowed
// too; it simply means there is no fallback.
//
// The caller holds no lock.
//
// Examples:
//
//	r.SetFallback("noop")            // "noop" has not registered yet
//	r.Register("noop", noopCodec)    // …it registers now
//	r.Get("anything")                => the noop codec, true
func (r *Registry) SetFallback(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.fallbackName = name
	r.fallback = r.codecs[name]
}

// resolveFallbackLocked returns the fallback codec, if there is one. The caller
// holds at least the read lock.
func (r *Registry) resolveFallbackLocked() (Codec, bool) {
	if r.fallback == nil {
		return nil, false
	}
	return r.fallback, true
}

// CHANGE CODE ABOVE THIS LINE
