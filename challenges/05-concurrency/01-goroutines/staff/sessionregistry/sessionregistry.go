// Package sessionregistry — Gopher Workplace challenge.
package sessionregistry

import "sync"

// Registry counts how often each session has been seen by the edge fleet. Every
// request handler touches it concurrently, so reads are cheap and writes are
// rare — which is why it is guarded by an RWMutex.
//
// The zero value is not usable; call NewRegistry.
type Registry struct {
	mu   sync.RWMutex
	seen map[string]int
}

// NewRegistry returns an empty registry ready for concurrent use.
func NewRegistry() *Registry {
	return &Registry{seen: make(map[string]int)}
}

// Touch records one more sighting of the session.
//
// Examples:
//
//	r.Touch("s1"); r.Count("s1") => 1
//	r.Touch("s1"); r.Touch("s1"); r.Count("s1") => 2
//	r.Count("never-seen")        => 0
func (r *Registry) Touch(session string) {
	// CHANGE CODE BELOW THIS LINE
	r.mu.RLock()
	defer r.mu.RUnlock()
	r.seen[session]++
	// CHANGE CODE ABOVE THIS LINE
}

// Count reports how often the session has been touched.
func (r *Registry) Count(session string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.seen[session]
}
