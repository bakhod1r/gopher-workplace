// Package pubsubtopics — Gopher Workplace challenge.
package pubsubtopics

// SubBuffer is the buffer size every subscriber channel is created with.
const SubBuffer = 16

// Broker routes messages from publishers to subscribers by topic. Publishers
// never learn who is listening, and subscribers never learn who published.
type Broker struct {
	subs map[string][]chan string
}

// NewBroker returns a Broker with no topics and no subscribers.
func NewBroker() *Broker {
	// TODO(candidate): build a Broker with an initialised subs map.
	panic("not implemented")
}

// Subscribe registers a new subscriber on topic and returns the channel its
// messages will arrive on. The channel is buffered with SubBuffer slots.
//
// Every call creates a separate subscription, so subscribing to the same topic
// twice yields two channels, each receiving its own copy of every message.
//
// Examples:
//
//	b := NewBroker()
//	ch := b.Subscribe("orders")   // a fresh buffered channel
//	other := b.Subscribe("orders") // a second, independent channel
func (b *Broker) Subscribe(topic string) <-chan string {
	// TODO(candidate): make a buffered channel, record it under topic, return it.
	panic("not implemented")
}

// Publish delivers msg to every subscriber of topic and reports how many
// subscribers it was delivered to. Publishing to a topic with no subscribers
// delivers nothing and returns 0 — it is not an error.
//
// Examples:
//
//	b := NewBroker()
//	ch := b.Subscribe("orders")
//	b.Publish("orders", "42")   => 1, and <-ch is "42"
//	b.Publish("shipping", "x")  => 0
func (b *Broker) Publish(topic, msg string) int {
	// TODO(candidate): send msg to each subscriber of topic, count the sends.
	panic("not implemented")
}
