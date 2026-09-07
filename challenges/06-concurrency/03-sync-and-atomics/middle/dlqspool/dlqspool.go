// Package dlqspool — Gopher Workplace challenge.
package dlqspool

import (
	"sync"
	"sync/atomic"
)

// Message is one undeliverable event parked in the dead-letter spool.
type Message struct {
	ID     string
	Reason string
}

// Spool is the in-memory dead-letter buffer of a message consumer. It holds
// the most recent failures for an operator to inspect, and it is deliberately
// lossy: when a downstream outage produces failures faster than anyone drains
// them, the spool must overwrite its oldest entry rather than grow without
// bound and take the process down with it. A ring buffer gives that behaviour
// with no allocation per message.
type Spool struct {
	mu       sync.Mutex
	buf      []Message
	head     int // index of the oldest message
	size     int // messages currently held
	capacity int
	pushed   atomic.Int64
	dropped  atomic.Int64
}

// NewSpool returns a Spool holding at most capacity messages. A capacity of
// zero or less collapses to one.
//
// Examples:
//
//	NewSpool(4).Len() => 0
//	NewSpool(0).Cap() => 1
func NewSpool(capacity int) *Spool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Push parks a message. It reports true if the message fitted, and false if it
// overwrote the oldest one — in which case the drop is counted.
//
// Examples:
//
//	s := NewSpool(2); s.Push(Message{ID: "a"})                        => true
//	s := NewSpool(1); s.Push(Message{ID: "a"}); s.Push(Message{ID: "b"}) => false
func (s *Spool) Push(m Message) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Drain removes and returns everything held, oldest first.
//
// Examples:
//
//	s := NewSpool(4); s.Push(Message{ID: "a"}); s.Push(Message{ID: "b"})
//	s.Drain() => [{a} {b}]; s.Len() => 0
func (s *Spool) Drain() []Message {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Len returns how many messages are parked.
func (s *Spool) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.size
}

// Cap returns the spool's bound.
func (s *Spool) Cap() int { return s.capacity }

// Pushed returns how many messages were ever offered.
func (s *Spool) Pushed() int64 { return s.pushed.Load() }

// Dropped returns how many messages were overwritten.
func (s *Spool) Dropped() int64 { return s.dropped.Load() }
