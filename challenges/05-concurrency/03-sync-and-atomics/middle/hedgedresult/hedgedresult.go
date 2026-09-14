// Package hedgedresult — Gopher Workplace challenge.
package hedgedresult

import "sync/atomic"

// Result is one replica's answer to a hedged read.
type Result struct {
	Replica string
	Value   string
	Attempt int64
}

// Race collects the answers to a hedged request. To cut tail latency the
// client asks three replicas the same question at once and uses whichever
// answers first; the slower two are wasted work whose answers must be
// discarded. The winner is published with a single compare-and-swap on a
// pointer, so exactly one answer is ever installed however close the finish.
type Race struct {
	winner  atomic.Pointer[Result]
	offers  atomic.Int64
	dropped atomic.Int64
}

// NewRace returns a Race with no result yet.
//
// Examples:
//
//	_, ok := NewRace().Winner() => false
//	NewRace().Offers()          => 0
func NewRace() *Race {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Offer submits a replica's answer and reports whether it won the race. An
// answer from an empty replica name is rejected outright; a losing answer is
// counted as dropped and never overwrites the winner.
//
// Examples:
//
//	r := NewRace(); r.Offer("eu-1", "42")                  => true
//	r := NewRace(); r.Offer("eu-1", "42"); r.Offer("us-1", "42") => false
//	NewRace().Offer("", "42")                              => false
func (r *Race) Offer(replica, value string) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Winner returns the winning answer and whether one has been decided.
//
// Examples:
//
//	r := NewRace(); r.Offer("eu-1", "42"); res, ok := r.Winner() => {eu-1 42 1}, true
//	NewRace().Winner()                                           => Result{}, false
func (r *Race) Winner() (Result, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Decided reports whether the race has a winner.
func (r *Race) Decided() bool { return r.winner.Load() != nil }

// Offers returns how many answers were submitted.
func (r *Race) Offers() int64 { return r.offers.Load() }

// Dropped returns how many answers arrived too late to matter.
func (r *Race) Dropped() int64 { return r.dropped.Load() }
