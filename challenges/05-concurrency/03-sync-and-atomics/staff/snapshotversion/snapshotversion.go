// Package snapshotversion — Gopher Workplace challenge.
package snapshotversion

import (
	"sync"
	"sync/atomic"
)

// Snapshot is an immutable view of the per-route error counts. Once published
// it is shared with every reader and must never change again.
type Snapshot struct {
	Version int64
	Counts  map[string]int64
}

// Total returns the sum of every count in the snapshot.
func (s *Snapshot) Total() int64 {
	var total int64
	for _, n := range s.Counts {
		total += n
	}
	return total
}

// Registry accumulates error counts. Writers serialise on a mutex; readers are
// lock-free and take whatever snapshot is current.
type Registry struct {
	mu      sync.Mutex
	current atomic.Pointer[Snapshot]
}

// Current returns the newest published snapshot. It is never nil.
func (r *Registry) Current() *Snapshot {
	if s := r.current.Load(); s != nil {
		return s
	}
	return &Snapshot{Counts: map[string]int64{}}
}

// Record adds one error against a route and publishes a new snapshot.
//
// Examples:
//
//	Record("/a"); Current().Counts["/a"]  => 1
//	Record("/a") twice                    => 2
func (r *Registry) Record(route string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	snap := r.Current()
	snap.Counts[route]++
	snap.Version++
	r.current.Store(snap)
	// CHANGE CODE ABOVE THIS LINE
}
