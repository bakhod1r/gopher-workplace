// Package atomicreadmodifybug — Gopher Workplace challenge.
package atomicreadmodifybug

import "sync/atomic"

// Sequence hands out monotonically increasing ids to concurrent callers.
type Sequence struct {
	n atomic.Int64
}

// Next returns the id it just claimed. The first call returns 1, and no two
// calls ever return the same value.
//
// Examples:
//
//	first Next() => 1, second => 2
func (s *Sequence) Next() int64 {
	// CHANGE CODE BELOW THIS LINE
	old := s.n.Load()
	s.n.Add(1)
	return old
	// CHANGE CODE ABOVE THIS LINE
}

// Claimed reports how many ids have been handed out.
func (s *Sequence) Claimed() int64 { return s.n.Load() }
