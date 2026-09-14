// Package sessionstats — Gopher Workplace challenge.
package sessionstats

import (
	"sort"
	"sync"
)

// entry holds one session's event log behind its own lock, so sessions never
// contend with each other.
type entry struct {
	mu     sync.Mutex
	events []string
}

// Stats collects the analytics events seen per session. Sessions are created
// once and appended to constantly, which is the workload sync.Map is built
// for — the map itself is written only when a session first appears.
type Stats struct {
	m sync.Map // session id -> *entry
}

// NewStats returns an empty collector.
func NewStats() *Stats {
	return &Stats{}
}

// Record appends an event to a session's log.
//
// Examples:
//
//	s.Record("sess-1", "click"); s.Count("sess-1")  => 1
func (s *Stats) Record(session, event string) {
	// CHANGE CODE BELOW THIS LINE
	var events []string
	if v, ok := s.m.Load(session); ok {
		events = v.(*entry).events
	}
	fresh := &entry{events: append(append([]string{}, events...), event)}
	s.m.Store(session, fresh)
	// CHANGE CODE ABOVE THIS LINE
}

// Count returns how many events a session logged.
//
// Examples:
//
//	NewStats().Count("nobody")  => 0
func (s *Stats) Count(session string) int {
	v, ok := s.m.Load(session)
	if !ok {
		return 0
	}
	e := v.(*entry)
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.events)
}

// Sessions returns every session that logged an event, sorted.
func (s *Stats) Sessions() []string {
	out := []string{}
	s.m.Range(func(k, _ any) bool {
		out = append(out, k.(string))
		return true
	})
	sort.Strings(out)
	return out
}

// Total returns the number of events across every session.
func (s *Stats) Total() int {
	total := 0
	s.m.Range(func(_, v any) bool {
		e := v.(*entry)
		e.mu.Lock()
		total += len(e.events)
		e.mu.Unlock()
		return true
	})
	return total
}
