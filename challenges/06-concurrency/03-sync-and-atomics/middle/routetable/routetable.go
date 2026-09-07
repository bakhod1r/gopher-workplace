// Package routetable — Gopher Workplace challenge.
package routetable

import "sync"

// Table maps a route prefix to the next hop that serves it. The control plane
// writes to it whenever a peer announces or withdraws a route; every request in
// the data plane reads from it. Reads outnumber writes by several orders of
// magnitude, so readers must not queue behind each other — only behind a writer.
//
// A Table is safe for concurrent use by any number of goroutines.
type Table struct {
	mu     sync.RWMutex
	routes map[string]string
}

// NewTable returns an empty Table.
//
// Examples:
//
//	NewTable().Len() => 0
func NewTable() *Table {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Update installs nextHop for prefix, replacing any previous entry.
//
// Examples:
//
//	t.Update("10.0.0.0/8", "hop-a"); t.Lookup("10.0.0.0/8") => "hop-a", true
func (t *Table) Update(prefix, nextHop string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Remove withdraws prefix. Removing an unknown prefix is not an error.
//
// Examples:
//
//	t.Remove("10.0.0.0/8"); t.Lookup("10.0.0.0/8") => "", false
func (t *Table) Remove(prefix string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Lookup returns the next hop for prefix. This is the data-plane path: many
// goroutines call it at once and none of them may block another.
//
// Examples:
//
//	t.Lookup("missing") => "", false
func (t *Table) Lookup(prefix string) (string, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Snapshot returns the whole table as of now. The caller owns the result: it
// may read it, keep it, and modify it without affecting the Table, and later
// writes to the Table must not change it.
//
// Examples:
//
//	s := t.Snapshot(); t.Update("p", "q"); s has no "p"
func (t *Table) Snapshot() map[string]string {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Len returns how many prefixes the table holds.
func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.routes)
}
