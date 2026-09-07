// Package apikeyrevoker — Gopher Workplace challenge.
package apikeyrevoker

import (
	"sync"
	"sync/atomic"
)

// Revoker holds the set of API keys an operator has pulled. Every single
// request checks it, and in a healthy fleet the set is empty for weeks at a
// time — so the common answer is "nothing is revoked". An atomic.Bool tripwire
// answers that case without touching the RWMutex at all; only once something
// has actually been revoked does a reader pay for a read lock.
type Revoker struct {
	mu      sync.RWMutex
	revoked map[string]int64 // key id -> tick it was revoked at
	any     atomic.Bool
	count   atomic.Int64
}

// NewRevoker returns an empty Revoker.
//
// Examples:
//
//	NewRevoker().Count()             => 0
//	NewRevoker().IsRevoked("k1")     => false
func NewRevoker() *Revoker {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Revoke pulls a key as of atTick and reports whether this call was the one
// that revoked it. Revoking an already-revoked key, or an empty id, reports
// false and changes nothing.
//
// Examples:
//
//	r := NewRevoker(); r.Revoke("k1", 7)              => true
//	r := NewRevoker(); r.Revoke("k1", 7); r.Revoke("k1", 9) => false
//	NewRevoker().Revoke("", 1)                        => false
func (r *Revoker) Revoke(keyID string, atTick int64) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// IsRevoked reports whether a key has been pulled. While nothing has ever been
// revoked it must answer from the atomic tripwire alone, taking no lock.
//
// Examples:
//
//	NewRevoker().IsRevoked("k1")                  => false
//	r := NewRevoker(); r.Revoke("k1", 7); r.IsRevoked("k1") => true
func (r *Revoker) IsRevoked(keyID string) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// RevokedAt returns the tick a key was pulled at, and whether it was pulled.
//
// Examples:
//
//	r := NewRevoker(); r.Revoke("k1", 7); r.RevokedAt("k1") => 7, true
//	NewRevoker().RevokedAt("k1")                            => 0, false
func (r *Revoker) RevokedAt(keyID string) (int64, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Count returns how many distinct keys have been revoked.
func (r *Revoker) Count() int64 {
	return r.count.Load()
}
