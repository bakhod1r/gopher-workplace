// Package registrymutatebug — Gopher Workplace challenge.
package registrymutatebug

import (
	"errors"
	"slices"
	"sync"
)

// ErrDuplicate is returned by Register when the name is already taken.
var ErrDuplicate = errors.New("registrymutatebug: name already registered")

// Backend is a named implementation resolved at run time.
type Backend struct {
	Name    string
	Region  string
	Weight  int
	Enabled bool
}

// Registry maps names to backends. It is read from every request goroutine and
// written from a config-reload goroutine, so every exported method takes the
// lock — including the ones that only look.
type Registry struct {
	mu       sync.RWMutex
	backends map[string]*Backend
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{backends: make(map[string]*Backend)}
}

// Register adds b under its own name.
func (r *Registry) Register(b Backend) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.backends[b.Name]; ok {
		return ErrDuplicate
	}
	copied := b
	r.backends[b.Name] = &copied
	return nil
}

// Lookup returns the backend registered under name.
func (r *Registry) Lookup(name string) (Backend, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.backends[name]
	if !ok {
		return Backend{}, false
	}
	return *b, true
}

// Len reports how many backends are registered.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.backends)
}

// Names returns every registered name, sorted.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.backends))
	for name := range r.backends {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// SetEnabled flips a backend's Enabled flag through the registry, which is the
// only supported way to change one.
func (r *Registry) SetEnabled(name string, enabled bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.backends[name]
	if !ok {
		return false
	}
	b.Enabled = enabled
	return true
}

// CHANGE CODE BELOW THIS LINE

// Snapshot returns the registry's contents for callers that want to inspect
// everything at once — an admin endpoint, a metrics dump, a health page.
//
// The snapshot is a *copy*: whatever the caller does to it, the registry keeps
// the state it had. Callers routinely filter the map they get back, delete
// entries they are not interested in, or flip fields for a what-if calculation,
// and none of that may reach the live registry.
//
// Examples:
//
//	snap := r.Snapshot()
//	delete(snap, "eu")
//	r.Len()            // unchanged
//	snap["us"].Weight = 99
//	r.Lookup("us")     // still the registered weight
func (r *Registry) Snapshot() map[string]*Backend {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]*Backend, len(r.backends))
	for name, b := range r.backends {
		out[name] = b
	}
	return out
}

// CHANGE CODE ABOVE THIS LINE

// Enabled returns the names of the enabled backends, sorted.
func (r *Registry) Enabled() []string {
	var names []string
	for name, b := range r.Snapshot() {
		if b.Enabled {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
