// Package rwlockstarvebug — Gopher Workplace challenge.
package rwlockstarvebug

import "sync"

// Registry holds per-endpoint request counters behind an RWMutex. Reads
// dominate, so the read path must take the lock exactly once: Go's RWMutex is
// not reentrant, and a writer that arrives between two nested RLocks blocks
// the second one forever.
type Registry struct {
	mu sync.RWMutex
	m  map[string]int

	// beforeEach, when set, runs once per key inside Total's loop. Tests use
	// it to schedule a writer in the middle of a read.
	beforeEach func(i int)
}

// NewRegistry builds an empty registry.
//
// Examples:
//
//	NewRegistry().Total() => 0
func NewRegistry() *Registry {
	return &Registry{m: make(map[string]int)}
}

// Set records a counter value for an endpoint. This is the write path.
//
// Examples:
//
//	r := NewRegistry(); r.Set("/a", 3); r.Get("/a") => 3
func (r *Registry) Set(key string, v int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[key] = v
}

// Get reads one endpoint's counter. This is the read path and it takes the
// read lock itself.
//
// Examples:
//
//	NewRegistry().Get("/missing") => 0
func (r *Registry) Get(key string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.m[key]
}

// Keys returns the endpoints currently tracked, in unspecified order.
func (r *Registry) Keys() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.m))
	for k := range r.m {
		out = append(out, k)
	}
	return out
}

// Total sums every endpoint's counter under a single consistent read.
//
// Examples:
//
//	r := NewRegistry(); r.Set("/a", 3); r.Set("/b", 4); r.Total() => 7
func (r *Registry) Total() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sum := 0
	i := 0
	for k := range r.m {
		if r.beforeEach != nil {
			r.beforeEach(i)
		}
		// CHANGE CODE BELOW THIS LINE
		sum += r.Get(k)
		// CHANGE CODE ABOVE THIS LINE
		i++
	}
	return sum
}
