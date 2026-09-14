// Package pubsubbroadcastbug — Gopher Workplace challenge.
package pubsubbroadcastbug

import (
	"errors"
	"sync"
)

// ErrClosed is returned by Publish once the broker has been closed.
var ErrClosed = errors.New("pubsubbroadcastbug: broker is closed")

// Handler receives one message. Handlers are user code: they do real work — a
// write, an HTTP call, a flush — so a handler takes milliseconds, not
// nanoseconds, and the broker must never assume otherwise.
type Handler func(msg string)

// Sub is one subscription.
type Sub struct {
	id      int
	topic   string
	handler Handler
}

// Broker fans messages out to handlers.
//
// A broadcast has to deliver to N subscribers. What it must not do is make the
// publisher pay N times the cost of one delivery, or hold the broker's lock
// while user code runs — a single slow handler would then stall every publisher
// and every subscription change in the process.
type Broker struct {
	mu     sync.Mutex
	subs   map[string][]*Sub
	nextID int
	closed bool
}

// NewBroker returns an open broker.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]*Sub)}
}

// Subscribe registers handler on topic and returns the subscription.
func (b *Broker) Subscribe(topic string, handler Handler) *Sub {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.nextID++
	s := &Sub{id: b.nextID, topic: topic, handler: handler}
	b.subs[topic] = append(b.subs[topic], s)
	return s
}

// Unsubscribe detaches s from its topic and reports whether it was attached.
func (b *Broker) Unsubscribe(s *Sub) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	subs := b.subs[s.topic]
	for i, other := range subs {
		if other == s {
			subs = append(subs[:i], subs[i+1:]...)
			if len(subs) == 0 {
				delete(b.subs, s.topic)
			} else {
				b.subs[s.topic] = subs
			}
			return true
		}
	}
	return false
}

// Count reports how many subscribers a topic has.
func (b *Broker) Count(topic string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs[topic])
}

// Close shuts the broker down. Later publishes fail with ErrClosed.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.closed = true
	clear(b.subs)
}

// CHANGE CODE BELOW THIS LINE

// Publish delivers msg to every subscriber of topic and reports how many
// handlers it ran.
//
// Delivery is a fan-out, not a queue: the handlers are independent of each
// other, so they run **concurrently**, and a publish costs about as long as the
// slowest handler rather than the sum of all of them. Publish still waits for
// them — it returns once every handler has finished — so a caller knows the
// broadcast is complete.
//
// User code must not run while the broker's lock is held: a handler that blocks
// would otherwise freeze Subscribe, Unsubscribe, Count and every other
// publisher.
//
// Examples:
//
//	// eight handlers that each take 50ms:
//	b.Publish("events", "x")  => 8, nil, in about 50ms — not 400ms
//	b.Close(); b.Publish(…)   => 0, ErrClosed
func (b *Broker) Publish(topic, msg string) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return 0, ErrClosed
	}

	n := 0
	for _, s := range b.subs[topic] {
		s.handler(msg)
		n++
	}
	return n, nil
}

// CHANGE CODE ABOVE THIS LINE
