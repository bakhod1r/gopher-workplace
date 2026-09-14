// Package singletonreset — Gopher Workplace challenge.
package singletonreset

import "sync"

// Registry is the process-wide feature-flag registry.
type Registry struct {
	mu    sync.RWMutex
	flags map[string]bool
}

// Enabled reports whether a flag is on. Unknown flags are off.
func (r *Registry) Enabled(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.flags[name]
}

// Set turns a flag on or off.
func (r *Registry) Set(name string, on bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.flags[name] = on
}

// Len reports how many flags are known.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.flags)
}

// builds counts how many registries have been built.
var builds int

// Builds reports how many registries have been built.
func Builds() int { return builds }

// build creates a registry seeded with the default flags.
func build() *Registry {
	builds++
	return &Registry{flags: map[string]bool{"beta": false, "verbose": false}}
}

// TODO(candidate): declare the state Get and Reset share.

// Get returns the process-wide registry, building it on first use.
//
// Every call returns the same registry until Reset is called. Get is called from
// many goroutines and must build exactly once.
//
// Examples:
//
//	Get() == Get()  // true
//	Get().Set("beta", true); Get().Enabled("beta")  // true
func Get() *Registry {
	// TODO(candidate): build once, then hand out the same registry.
	panic("not implemented")
}

// Reset drops the current registry so the next Get builds a fresh one.
//
// It is safe to call concurrently with Get, and safe to call when nothing has been
// built yet. A registry a caller already holds keeps working — Reset only affects
// what later Get calls return.
func Reset() {
	// TODO(candidate): forget the current registry, safely.
	panic("not implemented")
}
