// Package rwlockstarvebug — Gopher Workplace challenge.
package rwlockstarvebug

import "sync"

// Table is a read-mostly lookup table: writes are rare, reads happen on every
// request from every worker at once. Readers must be able to proceed
// concurrently with one another.
type Table struct {
	mu   sync.RWMutex
	data map[string]int
}

// NewTable returns a Table over the given data.
func NewTable(data map[string]int) *Table {
	cp := make(map[string]int, len(data))
	for k, v := range data {
		cp[k] = v
	}
	return &Table{data: cp}
}

// Set writes one entry. Writes exclude everything else.
func (t *Table) Set(k string, v int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data[k] = v
}

// Get reads one entry. Any number of Gets may be in progress at once.
//
// Examples:
//
//	four concurrent Gets can all be inside the function at the same time
func (t *Table) Get(k string) (int, bool) {
	// CHANGE CODE BELOW THIS LINE
	t.mu.Lock()
	defer t.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE
	v, ok := t.data[k]
	return v, ok
}

// GetWith reads one entry and runs fn while the read is in progress. It exists
// so the tests can observe how many readers are inside Get at once; production
// code just calls Get.
func (t *Table) GetWith(k string, fn func()) (int, bool) {
	done := make(chan struct{})
	go func() { defer close(done); fn() }()
	v, ok := t.Get(k)
	<-done
	return v, ok
}
