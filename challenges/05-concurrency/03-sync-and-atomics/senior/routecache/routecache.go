// Package routecache — Gopher Workplace challenge.
package routecache

import "sync"

// Table is the edge proxy's routing table: read on every single request,
// written only when the control plane pushes a new route. That read-heavy
// shape is exactly what sync.RWMutex is for.
type Table struct {
	mu     sync.RWMutex
	routes map[string]string
}

// NewTable returns an empty routing table.
func NewTable() *Table {
	return &Table{routes: map[string]string{}}
}

// Lookup returns the backend registered for a path.
//
// Examples:
//
//	t.Lookup("/api")  => "api-v2", true
//	t.Lookup("/nope") => "", false
func (t *Table) Lookup(path string) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	backend, ok := t.routes[path]
	return backend, ok
}

// Len reports how many routes are installed.
func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.routes)
}

// Install publishes a route, replacing any previous backend for that path.
// The control plane pushes many of these concurrently during a rollout.
//
// Examples:
//
//	t.Install("/api", "api-v2"); t.Lookup("/api")  => "api-v2", true
func (t *Table) Install(path, backend string) {
	// CHANGE CODE BELOW THIS LINE
	t.mu.RLock()
	defer t.mu.RUnlock()
	t.routes[path] = backend
	// CHANGE CODE ABOVE THIS LINE
}
