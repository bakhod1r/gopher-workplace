// Package lockheldcallbug — Gopher Workplace challenge.
package lockheldcallbug

import "sync"

// Registry stores counters and notifies observers when one changes.
type Registry struct {
	mu        sync.Mutex
	counts    map[string]int64
	observers []func(name string)
}

// NewRegistry returns an empty Registry.
func NewRegistry() *Registry {
	return &Registry{counts: make(map[string]int64)}
}

// Observe registers a callback run after each Add.
func (r *Registry) Observe(fn func(name string)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.observers = append(r.observers, fn)
}

// Get reports one counter.
func (r *Registry) Get(name string) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.counts[name]
}

// Add increases a counter and then notifies every observer. Observers run
// without the registry's lock held, so a callback may read the registry back —
// which is what an observer usually wants to do.
//
// Examples:
//
//	Add("a", 1) then an observer calling Get("a") sees 1
func (r *Registry) Add(name string, delta int64) {
	r.mu.Lock()
	r.counts[name] += delta
	observers := r.observers
	// CHANGE CODE BELOW THIS LINE
	for _, fn := range observers {
		fn(name)
	}
	r.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE
}
