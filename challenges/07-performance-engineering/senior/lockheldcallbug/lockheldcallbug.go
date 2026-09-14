// Package lockheldcallbug — Gopher Workplace challenge.
package lockheldcallbug

import "sync"

// Registry maps names to values behind a mutex. Callbacks handed to Range are
// user code of unknown cost, so they must run with the lock released.
type Registry struct {
	mu sync.Mutex
	m  map[string]int
}

// New builds an empty registry.
//
// Examples:
//
//	New().Len() => 0
func New() *Registry { return &Registry{m: make(map[string]int)} }

// Set stores a value.
func (r *Registry) Set(k string, v int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[k] = v
}

// Get reads a value.
func (r *Registry) Get(k string) (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[k]
	return v, ok
}

// Len reports the number of entries.
func (r *Registry) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.m)
}

// Range calls fn once per entry. The snapshot is taken under the lock; fn runs
// without it, so a callback may take as long as it likes and may call back
// into the registry.
//
// Examples:
//
//	r := New(); r.Set("a", 1); r.Range(fn) => fn("a", 1)
func (r *Registry) Range(fn func(k string, v int)) {
	r.mu.Lock()
	keys := make([]string, 0, len(r.m))
	vals := make([]int, 0, len(r.m))
	for k, v := range r.m {
		keys = append(keys, k)
		vals = append(vals, v)
	}
	// CHANGE CODE BELOW THIS LINE
	defer r.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE
	for i := range keys {
		fn(keys[i], vals[i])
	}
}
