// Package pubsubunsubbug — Gopher Workplace challenge.
package pubsubunsubbug

import (
	"errors"
	"sync"
)

// ErrClosed is returned by Publish once the broker has been closed.
var ErrClosed = errors.New("pubsubunsubbug: broker is closed")

// SubBuffer is the buffer size every subscriber channel is created with.
const SubBuffer = 8

// Sub is one subscription. C is the delivery channel; the broker owns it and is
// the only party allowed to close it.
type Sub struct {
	C     chan string
	topic string
	b     *Broker
	once  sync.Once
}

// Broker routes messages by topic. Subscriptions come and go for the lifetime of
// the process — a websocket connection subscribes on open and unsubscribes on
// close — so the topic map is written far more often than a start-up-only
// registry would be.
type Broker struct {
	mu     sync.Mutex
	subs   map[string][]*Sub
	closed bool
}

// NewBroker returns an open broker with no subscribers.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]*Sub)}
}

// Subscribe registers a new subscriber on topic.
func (b *Broker) Subscribe(topic string) *Sub {
	b.mu.Lock()
	defer b.mu.Unlock()

	s := &Sub{C: make(chan string, SubBuffer), topic: topic, b: b}
	if b.closed {
		s.once.Do(func() { close(s.C) })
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

// Retained reports how much the broker still holds for topic: one for every
// slot in the topic's subscriber list, plus one for the topic's own map entry.
// A topic nobody subscribes to any more must retain nothing — in a process that
// churns subscriptions all day, anything retained is retained forever.
func (b *Broker) Retained(topic string) int {
	b.mu.Lock()
	defer b.mu.Unlock()

	subs, ok := b.subs[topic]
	if !ok {
		return 0
	}
	return len(subs) + 1
}

// Publish delivers msg to every live subscriber of topic and reports how many
// received it. A subscriber whose buffer is full is skipped rather than allowed
// to block the publisher.
func (b *Broker) Publish(topic, msg string) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return 0, ErrClosed
	}
	n := 0
	for _, s := range b.subs[topic] {
		select {
		case s.C <- msg:
			n++
		default:
		}
	}
	return n, nil
}

// Close shuts the broker down, closing every live subscriber channel once.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}
	b.closed = true
	for topic, subs := range b.subs {
		for _, s := range subs {
			s.once.Do(func() { close(s.C) })
		}
		delete(b.subs, topic)
	}
}

// CHANGE CODE BELOW THIS LINE

// Unsubscribe detaches s from its topic. Afterwards the broker must not deliver
// to it, must not count it, and must not hold on to it: a long-lived process
// subscribes and unsubscribes millions of times, and anything the broker keeps
// is kept forever.
//
// The subscription's channel is closed exactly once so that a subscriber sitting
// in `for msg := range sub.C` ends its loop. Unsubscribe is idempotent, and safe
// to call on a broker that has already been closed.
//
// Examples:
//
//	s := b.Subscribe("orders")
//	s.Unsubscribe()
//	b.Count("orders")           => 0
//	b.Publish("orders", "x")    => 0, nil
//	s.Unsubscribe()             // no-op, no panic
func (s *Sub) Unsubscribe() {
	b := s.b
	b.mu.Lock()
	defer b.mu.Unlock()

	subs := b.subs[s.topic]
	for i, other := range subs {
		if other == s {
			subs = append(subs[:i], subs[i+1:]...)
			break
		}
	}
	if len(subs) == 0 {
		delete(b.subs, s.topic)
	}
	s.once.Do(func() { close(s.C) })
}

// CHANGE CODE ABOVE THIS LINE
