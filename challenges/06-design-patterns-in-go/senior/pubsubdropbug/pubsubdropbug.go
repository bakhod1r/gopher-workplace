// Package pubsubdropbug — Gopher Workplace challenge.
package pubsubdropbug

import (
	"errors"
	"sync"
)

// ErrClosed is returned by Publish once the broker has been closed.
var ErrClosed = errors.New("pubsubdropbug: broker is closed")

// SubBuffer is the buffer every subscriber channel is created with. It is the
// amount of lateness a subscriber is allowed before its messages start being
// dropped.
const SubBuffer = 4

// Sub is one subscription. C is the delivery channel; Dropped counts what this
// subscription lost by being too slow.
type Sub struct {
	C       chan string
	topic   string
	dropped int
}

// Dropped reports how many messages this subscription has lost.
func (s *Sub) Dropped() int { return s.dropped }

// Backlog reports how many messages are queued for this subscription.
func (s *Sub) Backlog() int { return len(s.C) }

// Broker fans messages out to subscribers.
//
// The contract with subscribers is explicit and one-sided: keep up, or lose
// messages. A metrics sink that stalls must never be able to stall the request
// path that is publishing to it, so the publisher does not wait — it drops, and
// counts what it dropped.
type Broker struct {
	mu     sync.Mutex
	subs   map[string][]*Sub
	closed bool
}

// NewBroker returns an open broker.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]*Sub)}
}

// Subscribe registers a subscriber on topic.
func (b *Broker) Subscribe(topic string) *Sub {
	b.mu.Lock()
	defer b.mu.Unlock()

	s := &Sub{C: make(chan string, SubBuffer), topic: topic}
	b.subs[topic] = append(b.subs[topic], s)
	return s
}

// Count reports how many subscribers a topic has.
func (b *Broker) Count(topic string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs[topic])
}

// Close shuts the broker down, closing every subscriber channel once.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}
	b.closed = true
	for topic, subs := range b.subs {
		for _, s := range subs {
			close(s.C)
		}
		delete(b.subs, topic)
	}
}

// Stats reports what one Publish did.
type Stats struct {
	// Delivered counts the subscriptions that received the message.
	Delivered int
	// Dropped counts the subscriptions that were too far behind to take it.
	Dropped int
}

// CHANGE CODE BELOW THIS LINE

// Publish fans msg out to every subscriber of topic and reports what happened.
//
// It never waits for a subscriber. A subscription whose buffer is full is
// skipped: the message is dropped, the subscription's counter goes up, and the
// publisher moves on to the next subscriber. Publishing must take about the same
// time whether the subscribers are draining or stalled — the publisher is on the
// request path, and the subscribers are not.
//
// Publishing to a closed broker delivers nothing and returns ErrClosed.
//
// Examples:
//
//	b.Publish("metrics", "1")            => Stats{Delivered: 1}, nil
//	// with one subscriber's buffer full:
//	b.Publish("metrics", "9")            => Stats{Delivered: 0, Dropped: 1}, nil
//	b.Close(); b.Publish("metrics", "x") => Stats{}, ErrClosed
func (b *Broker) Publish(topic, msg string) (Stats, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return Stats{}, ErrClosed
	}

	var st Stats
	for _, s := range b.subs[topic] {
		s.C <- msg
		st.Delivered++
	}
	return st, nil
}

// CHANGE CODE ABOVE THIS LINE
