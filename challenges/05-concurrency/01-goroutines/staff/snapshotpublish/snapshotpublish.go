// Package snapshotpublish — Gopher Workplace challenge.
package snapshotpublish

import "sync"

// Settings holds the feature flags every request handler reads. Handlers take a
// snapshot and then read from it for the whole request, so a snapshot must be a
// stable view: whatever the reload goroutine does afterwards, the map a handler
// is holding must not change under it.
//
// The zero value is not usable; call NewSettings.
type Settings struct {
	mu      sync.RWMutex
	current map[string]string
}

// NewSettings returns settings seeded with the given flags.
func NewSettings(initial map[string]string) *Settings {
	current := make(map[string]string, len(initial))
	for k, v := range initial {
		current[k] = v
	}
	return &Settings{current: current}
}

// Snapshot returns the flag set a handler should serve one request with.
func (s *Settings) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

// Apply publishes a new revision of the flags.
//
// Examples:
//
//	s.Apply(map[string]string{"beta": "on"}); s.Snapshot()["beta"] => "on"
//	s.Apply(nil)                                                   => flags unchanged
//	handler holding an older snapshot                              => still sees its own revision
func (s *Settings) Apply(updates map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	for key, value := range updates {
		s.current[key] = value
	}
	// CHANGE CODE ABOVE THIS LINE
}
