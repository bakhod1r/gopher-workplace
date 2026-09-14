// Package idsequencer — Gopher Workplace challenge.
package idsequencer

import "sync/atomic"

// Sequencer hands out unique record ids from a range this process leased from
// the id service. The lease has a hard ceiling: handing out an id past it would
// collide with another process's range, so the sequencer must stop dead at the
// limit rather than wrap or overshoot. That ceiling is what forces a
// compare-and-swap retry loop — a plain Add cannot refuse.
type Sequencer struct {
	next  atomic.Uint64 // highest id handed out so far
	limit uint64        // last id this process may hand out
	start uint64
}

// NewSequencer returns a Sequencer over the ids start+1 .. limit. A limit below
// start yields a sequencer that hands out nothing.
//
// Examples:
//
//	NewSequencer(0, 100).Remaining() => 100
//	NewSequencer(50, 10).Remaining() => 0
func NewSequencer(start, limit uint64) *Sequencer {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Next hands out the following id, reporting false once the lease is used up.
//
// Examples:
//
//	s := NewSequencer(0, 2); s.Next() => 1, true
//	s := NewSequencer(0, 1); s.Next(); s.Next() => 0, false
func (s *Sequencer) Next() (uint64, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Reserve takes a whole block of n ids at once and returns its inclusive
// bounds. It reports false if n is zero or the lease has fewer than n ids
// left; a partial block is never handed out.
//
// Examples:
//
//	s := NewSequencer(0, 100); s.Reserve(10) => 1, 10, true
//	s := NewSequencer(0, 5); s.Reserve(10)   => 0, 0, false
//	NewSequencer(0, 100).Reserve(0)          => 0, 0, false
func (s *Sequencer) Reserve(n uint64) (uint64, uint64, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Issued returns how many ids have been handed out.
func (s *Sequencer) Issued() uint64 {
	return s.next.Load() - s.start
}

// Remaining returns how many ids the lease still holds.
func (s *Sequencer) Remaining() uint64 {
	return s.limit - s.next.Load()
}
