// Package replicalag — Gopher Workplace challenge.
package replicalag

import (
	"sort"
	"sync"
	"sync/atomic"
)

// Monitor tracks how far each read replica trails the primary. Replicas report
// continuously and independently, and the routing layer reads the numbers on
// every query to decide where to send it. The key set is large and each key is
// touched by its own reporter, so a sync.Map of atomic gauges fits far better
// than one mutex over a map: reporters never contend with each other, and a
// reader never blocks a reporter.
type Monitor struct {
	gauges  sync.Map // replica name -> *atomic.Int64 (lag in ticks)
	reports atomic.Int64
}

// Report records a replica's current lag, creating its gauge on first sight.
// An empty replica name is ignored.
//
// Examples:
//
//	var m Monitor; m.Report("r1", 40); m.Lag("r1") => 40, true
//	var m Monitor; m.Report("", 40); m.Replicas()  => 0
func (m *Monitor) Report(replica string, lag int64) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Lag returns a replica's last reported lag and whether it has ever reported.
//
// Examples:
//
//	var m Monitor; m.Report("r1", 40); m.Lag("r1") => 40, true
//	var m Monitor; m.Lag("gone")                   => 0, false
func (m *Monitor) Lag(replica string) (int64, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Laggards returns every replica lagging by strictly more than threshold,
// sorted by name.
//
// Examples:
//
//	m.Report("r1", 10); m.Report("r2", 90); m.Laggards(50) => ["r2"]
//	m.Report("r1", 10); m.Laggards(10)                     => []
func (m *Monitor) Laggards(threshold int64) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Names returns every known replica, sorted. It is provided as a worked
// example of scanning the map with Range.
func (m *Monitor) Names() []string {
	out := []string{}
	m.gauges.Range(func(k, _ any) bool {
		out = append(out, k.(string))
		return true
	})
	sort.Strings(out)
	return out
}

// Replicas returns how many replicas have ever reported.
func (m *Monitor) Replicas() int {
	n := 0
	m.gauges.Range(func(_, _ any) bool {
		n++
		return true
	})
	return n
}

// Reports returns how many reports have been recorded.
func (m *Monitor) Reports() int64 {
	return m.reports.Load()
}
