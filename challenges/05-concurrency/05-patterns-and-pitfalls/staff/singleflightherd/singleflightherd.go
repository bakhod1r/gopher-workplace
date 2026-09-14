// Package singleflightherd — Gopher Workplace challenge.
package singleflightherd

import "sync"

// Group collapses concurrent recomputations of the same key.
//
// The report behind a key takes seconds to build and hammers the warehouse. When
// a cache entry expires, every request that was being served from it arrives
// here at the same instant — that is the stampede, and one expiry must cost one
// rebuild, not one per waiting request.
//
// Nothing is cached here: a call that arrives after the rebuild has finished
// must rebuild again. Only *concurrent* calls share a result.
type Group struct {
	mu sync.Mutex
	// inflight holds the rebuild in progress for a key, if any.
	inflight map[string]*call
}

// call is one rebuild that callers can wait for.
type call struct {
	wg  sync.WaitGroup
	val int
}

// Do returns the value for key, rebuilding it with build if no rebuild for that
// key is already running.
//
// Examples:
//
//	100 concurrent Do("q1", build)  => build runs once, all 100 get its value
//	Do("q1", build) after it finished => build runs again
func (g *Group) Do(key string, build func() int) int {
	// CHANGE CODE BELOW THIS LINE
	g.mu.Lock()
	if g.inflight == nil {
		g.inflight = make(map[string]*call)
	}
	g.mu.Unlock()

	// Rebuild the report for this caller.
	return build()
	// CHANGE CODE ABOVE THIS LINE
}
