// Package pubsubbuffer — Gopher Workplace challenge.
package pubsubbuffer

// Policy says what a publisher does when a subscriber's buffer is full. There is
// no safe default: every choice loses something — a message, an ordering
// guarantee, or the publisher's liveness — so the subscriber has to pick.
type Policy int

const (
	// DropNewest discards the message being published. The subscriber keeps the
	// oldest backlog, which is what a log tail or an audit feed wants.
	DropNewest Policy = iota
	// DropOldest evicts the oldest queued message to make room. The subscriber
	// keeps the freshest data, which is what a metrics or price feed wants.
	DropOldest
	// Block makes the publisher wait for room. Nothing is lost and the producer
	// is slowed to the consumer's pace — backpressure, at the cost of coupling
	// the publisher's latency to the slowest subscriber.
	Block
)

// Sub is one subscription. C is the delivery channel; Dropped counts the
// messages this subscription lost to its policy.
type Sub struct {
	C       chan string
	policy  Policy
	dropped int
}

// Policy reports the subscription's overflow policy.
func (s *Sub) Policy() Policy { return s.policy }

// Dropped reports how many messages this subscription has lost.
func (s *Sub) Dropped() int { return s.dropped }

// Broker routes messages by topic. Subscribers choose their own buffer size and
// overflow policy, so one slow consumer does not dictate the behaviour of the
// rest.
type Broker struct {
	subs map[string][]*Sub
}

// NewBroker returns an empty broker.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]*Sub)}
}

// Stats reports what one Publish did.
type Stats struct {
	// Delivered counts subscriptions the message reached.
	Delivered int
	// Dropped counts subscriptions that lost a message to their policy —
	// either this one (DropNewest) or an older one (DropOldest).
	Dropped int
}

// Subscribe registers a subscriber on topic with a buffer of the given size and
// the given overflow policy. A buffer below 0 is treated as 0 — an unbuffered
// subscription, which under Block means the publisher waits for a live receiver.
//
// Examples:
//
//	s := b.Subscribe("prices", 2, DropOldest)
//	s.C          // buffered, capacity 2
//	s.Policy()   => DropOldest
func (b *Broker) Subscribe(topic string, buffer int, p Policy) *Sub {
	// TODO(candidate): build the subscription and record it under the topic.
	panic("not implemented")
}

// Publish sends msg to every subscriber of topic and reports what happened.
//
// Per subscription:
//   - room in the buffer: the message is delivered.
//   - full, DropNewest: the message is discarded; the subscription's Dropped
//     counter goes up and it is not counted as delivered.
//   - full, DropOldest: the oldest queued message is discarded to make room, the
//     new one is delivered, and Dropped goes up — a dropped delivery counts as
//     both.
//   - full, Block: Publish waits for the subscriber to receive.
//
// A topic nobody subscribes to is not an error; it delivers nothing. With a
// zero-size buffer and no receiver there is nothing to evict, so DropOldest
// behaves like DropNewest.
//
// Examples:
//
//	b.Publish("prices", "1")  => Stats{Delivered: 1}
//	// with a full DropNewest buffer:
//	b.Publish("prices", "9")  => Stats{Delivered: 0, Dropped: 1}
func (b *Broker) Publish(topic, msg string) Stats {
	// TODO(candidate): apply each subscription's policy and tally the result.
	panic("not implemented")
}

// Backlog reports how many messages are queued for s but not yet received.
//
// Examples:
//
//	b.Publish("prices", "1"); s.Backlog()  => 1
func (s *Sub) Backlog() int {
	// TODO(candidate): report the queued messages without consuming any.
	panic("not implemented")
}
