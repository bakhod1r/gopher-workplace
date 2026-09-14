// Package sessionmap — Gopher Workplace challenge.
package sessionmap

import "sync"

// Store counts activity per session. Every request touches its own session;
// the reaper walks the whole store from another goroutine.
type Store struct {
	mu       sync.RWMutex
	sessions map[string]int64
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{sessions: make(map[string]int64)}
}

// Touch records one request against a session.
//
// Examples:
//
//	Touch("s1"); Hits("s1")  => 1
//	Touch("s1") twice        => 2
func (s *Store) Touch(id string) {
	// CHANGE CODE BELOW THIS LINE
	s.mu.RLock()
	defer s.mu.RUnlock()
	// CHANGE CODE ABOVE THIS LINE

	s.sessions[id]++
}

// Hits returns the activity count for a session.
func (s *Store) Hits(id string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.sessions[id]
}

// Total returns the activity across every session.
func (s *Store) Total() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var total int64
	for _, n := range s.sessions {
		total += n
	}
	return total
}
