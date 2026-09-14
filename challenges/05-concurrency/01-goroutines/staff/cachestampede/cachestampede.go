// Package cachestampede — Gopher Workplace challenge.
package cachestampede

import "sync"

// RouteTable is the routing table every request goroutine consults. It is built
// on first use and never changes afterwards, so the build must happen exactly
// once no matter how many requests arrive together.
//
// The zero value is ready to use.
type RouteTable struct {
	mu    sync.Mutex
	ready bool
	table map[string]int
}

// Lookup returns the weight configured for key, building the table on first
// use. It is safe for concurrent use by any number of goroutines.
//
// Examples:
//
//	(&RouteTable{}).Lookup("eu", build) => the weight build assigned to "eu"
//	table.Lookup("missing", build)      => 0
//	1000 concurrent Lookups             => build called exactly once
func (t *RouteTable) Lookup(key string, build func() map[string]int) int {
	// CHANGE CODE BELOW THIS LINE
	if !t.ready {
		t.mu.Lock()
		if !t.ready {
			t.table = build()
			t.ready = true
		}
		t.mu.Unlock()
	}
	return t.table[key]
	// CHANGE CODE ABOVE THIS LINE
}
