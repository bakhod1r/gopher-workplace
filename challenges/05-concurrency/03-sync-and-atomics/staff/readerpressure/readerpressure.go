// Package readerpressure — Gopher Workplace challenge.
package readerpressure

import "sync"

// Table is the routing table every request consults. It is written once every
// few minutes by the control-plane watcher and read by every request
// goroutine, so readers must be able to run concurrently with each other.
type Table struct {
	mu     sync.RWMutex
	routes map[string]string

	// inLookup counts the goroutines currently inside Lookup's critical
	// section; tests use it to observe reader concurrency.
	inLookup func()
}

// NewTable returns a table with the given routes.
func NewTable(routes map[string]string) *Table {
	copied := make(map[string]string, len(routes))
	for k, v := range routes {
		copied[k] = v
	}
	return &Table{routes: copied}
}

// Install replaces the whole routing table.
func (t *Table) Install(routes map[string]string) {
	copied := make(map[string]string, len(routes))
	for k, v := range routes {
		copied[k] = v
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.routes = copied
}

// Lookup returns the backend for a host.
//
// Examples:
//
//	NewTable({"a":"be1"}).Lookup("a")  => "be1", true
//	NewTable(nil).Lookup("a")          => "", false
func (t *Table) Lookup(host string) (string, bool) {
	// CHANGE CODE BELOW THIS LINE
	t.mu.Lock()
	defer t.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE

	if t.inLookup != nil {
		t.inLookup()
	}

	backend, ok := t.routes[host]

	return backend, ok
}
