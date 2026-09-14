// Package pubsubclose — Gopher Workplace challenge.
package pubsubclose

import "errors"

// SubBuffer is the buffer size every subscriber channel is created with.
const SubBuffer = 8

// ErrClosed is returned by Publish once the broker has been closed.
var ErrClosed = errors.New("pubsubclose: broker is closed")

// Broker routes messages by topic and owns the lifetime of every subscriber
// channel it hands out: the broker creates them, and only the broker closes
// them. Build one with NewBroker.
type Broker struct {
	subs   map[string][]chan string
	closed bool
}

// NewBroker returns an open Broker with no subscribers.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]chan string)}
}

// Closed reports whether the broker has been closed.
func (b *Broker) Closed() bool { return b.closed }

// Subscribe registers a new subscriber on topic and returns its buffered
// channel. Subscribing to a closed broker is legal and returns an already
// closed channel, so a late subscriber sees "no more messages" rather than
// waiting forever.
//
// Examples:
//
//	b := NewBroker()
//	ch := b.Subscribe("orders")  // open, buffered
//	b.Close()
//	late := b.Subscribe("orders") // <-late returns immediately, not ok
func (b *Broker) Subscribe(topic string) <-chan string {
	// TODO(candidate): on a closed broker hand back a closed channel; otherwise
	// create, record and return a buffered one.
	panic("not implemented")
}

// Publish delivers msg to every subscriber of topic and reports how many
// subscribers received it. On a closed broker it delivers nothing and returns
// (0, ErrClosed) — publishing after Close must never send on a closed channel.
//
// Examples:
//
//	b.Publish("orders", "42")  => 1, nil
//	b.Close()
//	b.Publish("orders", "43")  => 0, ErrClosed
func (b *Broker) Publish(topic, msg string) (int, error) {
	// TODO(candidate): refuse to publish on a closed broker, else fan out.
	panic("not implemented")
}

// Close shuts the broker down, closing every subscriber channel exactly once so
// that each subscriber's range loop ends. Buffered messages already delivered
// stay readable: a subscriber drains them first and only then sees the channel
// closed.
//
// Close is idempotent. Calling it twice is not an error and must not close any
// channel a second time.
//
// Examples:
//
//	b.Close()  // every subscriber channel is now closed
//	b.Close()  // no-op, no panic
func (b *Broker) Close() {
	// TODO(candidate): close each subscriber channel once, and mark the broker
	// closed so a second Close does nothing.
	panic("not implemented")
}
