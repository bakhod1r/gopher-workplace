// Package metricsnapshot — Gopher Workplace challenge.
package metricsnapshot

import "sync"

// Gauge is one metric series. Each series carries its own lock so that hot
// series do not contend with cold ones.
type Gauge struct {
	mu sync.Mutex
	n  int64
}

// Registry holds the process metrics. Request goroutines add to gauges while
// the scrape endpoint snapshots them.
type Registry struct {
	names  []string
	gauges []Gauge
}

// NewRegistry returns a registry with one gauge per name.
func NewRegistry(names []string) *Registry {
	return &Registry{names: names, gauges: make([]Gauge, len(names))}
}

// Add adds delta to gauge i.
//
// Examples:
//
//	r.Add(0, 5); r.Snapshot()  => [5]
func (r *Registry) Add(i int, delta int64) {
	g := &r.gauges[i]
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n += delta
}

// Names returns the registered series names.
func (r *Registry) Names() []string { return r.names }

// Snapshot reads every gauge and returns the values, in registration order.
// The scrape endpoint calls it while requests are still updating the gauges,
// so every read must be taken under that gauge's own lock.
//
// Examples:
//
//	NewRegistry([]string{"a", "b"}).Snapshot()  => [0 0]
func (r *Registry) Snapshot() []int64 {
	out := make([]int64, len(r.gauges))
	// CHANGE CODE BELOW THIS LINE
	snap := make([]Gauge, len(r.gauges))
	copy(snap, r.gauges)
	for i := range snap {
		g := &snap[i]
		g.mu.Lock()
		out[i] = g.n
		g.mu.Unlock()
	}
	// CHANGE CODE ABOVE THIS LINE
	return out
}
