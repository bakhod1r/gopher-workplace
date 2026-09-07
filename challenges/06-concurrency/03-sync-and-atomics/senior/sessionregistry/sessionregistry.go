// Package sessionregistry — Gopher Workplace challenge.
package sessionregistry

import "sync"

// Session is one logged-in browser session.
type Session struct {
	ID   string
	User string
	Hits int
}

// Registry is the in-memory session store the auth middleware hits on every
// request. Lookups and updates run under one mutex.
type Registry struct {
	mu       sync.Mutex
	sessions map[string]*Session
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{sessions: map[string]*Session{}}
}

// Add stores a session under its ID, replacing any previous one.
//
// Examples:
//
//	r.Add(&Session{ID: "s1", User: "ana"})
func (r *Registry) Add(s *Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[s.ID] = s
}

// Touch records a request against a session and returns it. A session that is
// not in the store yields nil, false — an expired cookie, which is the common
// case on a public endpoint and must leave the registry usable.
//
// Examples:
//
//	r.Touch("s1")       => &Session{ID: "s1", Hits: 1}, true
//	r.Touch("missing")  => nil, false
func (r *Registry) Touch(id string) (*Session, bool) {
	// CHANGE CODE BELOW THIS LINE
	r.mu.Lock()
	s, ok := r.sessions[id]
	if !ok {
		return nil, false
	}
	s.Hits++
	r.mu.Unlock()
	return s, true
	// CHANGE CODE ABOVE THIS LINE
}

// Len reports how many sessions are stored.
func (r *Registry) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sessions)
}
