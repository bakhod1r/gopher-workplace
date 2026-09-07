// Package tokenmint — Gopher Workplace challenge.
package tokenmint

import "sync"

// Mint issues session tokens and keeps the currently valid one per slot. The
// audit job asks for a snapshot of the live tokens and then spends a while
// writing it to durable storage — during which the mint keeps rotating tokens.
//
// A snapshot is a record of one instant: whatever the mint does afterwards, the
// audit record must still describe the state it was taken from.
type Mint struct {
	mu     sync.Mutex
	tokens []string
}

// NewMint returns a mint with slots tokens, each at its initial value.
func NewMint(slots int) *Mint {
	m := &Mint{tokens: make([]string, slots)}
	for i := range m.tokens {
		m.tokens[i] = "initial"
	}
	return m
}

// Rotate replaces the token in one slot.
func (m *Mint) Rotate(slot int, token string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tokens[slot] = token
}

// Snapshot returns the live tokens as they stand right now.
//
// Examples:
//
//	s := m.Snapshot(); m.Rotate(0, "new")  => s[0] still holds the old token
func (m *Mint) Snapshot() []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	return m.tokens
	// CHANGE CODE ABOVE THIS LINE
}
