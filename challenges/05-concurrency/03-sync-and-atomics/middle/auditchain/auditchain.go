// Package auditchain — Gopher Workplace challenge.
package auditchain

import (
	"sync"
	"sync/atomic"
)

// Entry is one tamper-evident record in the audit trail. Hash folds the
// previous entry's hash together with this entry's action, so any edit to an
// earlier entry invalidates every entry after it.
type Entry struct {
	Seq    int64
	Action string
	Hash   uint64
}

// Chain is the compliance audit trail. Handlers across the service append to
// it concurrently, and an auditor may verify it at any moment. Because each
// entry's hash depends on the one before it, the sequence number, the hash
// chaining and the append are a single indivisible step: two goroutines that
// interleave any part of it produce a chain that no longer verifies.
type Chain struct {
	mu      sync.Mutex
	entries []Entry
	head    uint64
	seq     atomic.Int64
}

// linkHash folds an action into the running chain hash (FNV-1a).
func linkHash(prev uint64, action string) uint64 {
	h := prev ^ 0xcbf29ce484222325
	for i := 0; i < len(action); i++ {
		h ^= uint64(action[i])
		h *= 0x100000001b3
	}
	return h
}

// NewChain returns an empty Chain.
//
// Examples:
//
//	NewChain().Len()      => 0
//	NewChain().Verify()   => true
func NewChain() *Chain {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Append adds an action to the trail and returns the entry it created.
// Sequence numbers start at 1 and are handed out with no gaps and no repeats.
//
// Examples:
//
//	c := NewChain(); c.Append("login").Seq          => 1
//	c := NewChain(); c.Append("a"); c.Append("b").Seq => 2
func (c *Chain) Append(action string) Entry {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Entries returns a copy of the trail, oldest first. The caller may keep or
// mutate the result without affecting the chain.
//
// Examples:
//
//	c := NewChain(); c.Append("login"); len(c.Entries()) => 1
func (c *Chain) Entries() []Entry {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Verify recomputes the whole chain and reports whether every entry's hash and
// sequence number still line up. An empty chain verifies.
//
// Examples:
//
//	c := NewChain(); c.Append("login"); c.Verify() => true
func (c *Chain) Verify() bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Len returns how many entries the trail holds.
func (c *Chain) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
