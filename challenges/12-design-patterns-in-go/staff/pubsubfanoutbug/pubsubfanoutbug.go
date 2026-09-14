// Package pubsubfanoutbug — Gopher Workplace challenge.
package pubsubfanoutbug

import (
	"errors"
	"slices"
	"sync"
)

// ErrClosed is returned by Publish once the broker has been closed.
var ErrClosed = errors.New("pubsubfanoutbug: broker is closed")

// SubBuffer is the buffer every subscriber channel is created with.
const SubBuffer = 8

// Sub is one subscription.
//
// Its channel is closed exactly once, by the subscription itself, so that a
// subscriber ranging over C sees the range end. Once that has happened the
// channel must never be sent on again — a send on a closed channel panics, and
// it panics on the *publisher's* goroutine.
type Sub struct {
	C chan string

	topic string
	b     *Broker

	// mu guards closed and the channel's send side. Anything that sends on C,
	// and the close itself, has to agree on it.
	mu     sync.Mutex
	closed bool
}

// Closed reports whether the subscription has been closed.
func (s *Sub) Closed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// shutdown closes the subscription's channel exactly once.
func (s *Sub) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return
	}
	s.closed = true
	close(s.C)
}

// Broker fans messages out to subscribers.
//
// Delivery happens outside the broker's lock — a slow subscriber must not freeze
// the broker — which means a subscription can be torn down by another goroutine
// while a publisher is in the middle of delivering to it. That overlap is normal
// operation, not an edge case: connections close while messages are in flight.
type Broker struct {
	mu     sync.Mutex
	subs   map[string][]*Sub
	closed bool

	hookMu sync.Mutex
	hook   func()
}

// NewBroker returns an open broker.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]*Sub)}
}

// SetPreSendHook installs fn, called by Publish after it has snapshotted the
// subscriber list and before it delivers anything. It is instrumentation: it
// lets a test interleave an unsubscribe with a delivery deterministically. Pass
// nil to remove it.
func (b *Broker) SetPreSendHook(fn func()) {
	b.hookMu.Lock()
	defer b.hookMu.Unlock()
	b.hook = fn
}

func (b *Broker) preSendHook() func() {
	b.hookMu.Lock()
	defer b.hookMu.Unlock()
	return b.hook
}

// Subscribe registers a subscriber on topic.
func (b *Broker) Subscribe(topic string) *Sub {
	b.mu.Lock()
	defer b.mu.Unlock()

	s := &Sub{C: make(chan string, SubBuffer), topic: topic, b: b}
	if b.closed {
		s.shutdown()
		return s
	}
	b.subs[topic] = append(b.subs[topic], s)
	return s
}

// Count reports how many live subscribers a topic has.
func (b *Broker) Count(topic string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs[topic])
}

// Unsubscribe detaches s and closes its channel. It is idempotent.
func (s *Sub) Unsubscribe() {
	b := s.b

	b.mu.Lock()
	subs := b.subs[s.topic]
	for i, other := range subs {
		if other == s {
			subs = slices.Delete(subs, i, i+1)
			if len(subs) == 0 {
				delete(b.subs, s.topic)
			} else {
				b.subs[s.topic] = subs
			}
			break
		}
	}
	b.mu.Unlock()

	s.shutdown()
}

// Publish delivers msg to every subscriber of topic and reports how many
// received it. The subscriber list is snapshotted under the broker's lock and
// delivered to outside it.
func (b *Broker) Publish(topic, msg string) (int, error) {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return 0, ErrClosed
	}
	subs := slices.Clone(b.subs[topic])
	b.mu.Unlock()

	if fn := b.preSendHook(); fn != nil {
		fn()
	}

	n := 0
	for _, s := range subs {
		if s.deliver(msg) {
			n++
		}
	}
	return n, nil
}

// Close shuts the broker down, closing every live subscription once.
func (b *Broker) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	var all []*Sub
	for topic, subs := range b.subs {
		all = append(all, subs...)
		delete(b.subs, topic)
	}
	b.mu.Unlock()

	for _, s := range all {
		s.shutdown()
	}
}

// CHANGE CODE BELOW THIS LINE

// deliver hands msg to this subscription and reports whether it was taken.
//
// It runs on the publisher's goroutine, outside the broker's lock, so the
// subscription may be torn down by another goroutine at any moment — including
// between the publisher snapshotting the list and this call. A subscription that
// has been closed simply does not take the message: it reports false. What must
// never happen is a send on the closed channel, because that panic lands on the
// publisher and takes the process with it.
//
// A subscriber that is behind is skipped rather than waited for.
//
// Examples:
//
//	s.deliver("x")        => true   // there was room
//	// with the buffer full:
//	s.deliver("x")        => false
//	// after s.Unsubscribe():
//	s.deliver("x")        => false, and no panic
func (s *Sub) deliver(msg string) bool {
	select {
	case s.C <- msg:
		return true
	default:
		return false
	}
}

// CHANGE CODE ABOVE THIS LINE
