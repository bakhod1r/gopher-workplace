// Package pubsubcount — Gopher Workplace challenge.
package pubsubcount

// SubBuffer is the buffer size every subscriber channel is created with.
const SubBuffer = 8

// Broker routes messages by topic and can report who is listening. The zero
// Broker is not usable; build one with NewBroker.
type Broker struct {
	subs map[string][]chan string
}

// NewBroker returns an empty Broker.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string][]chan string)}
}

// Publish delivers msg to every subscriber of topic.
func (b *Broker) Publish(topic, msg string) {
	for _, ch := range b.subs[topic] {
		ch <- msg
	}
}

// Subscribe registers a new subscriber on topic and returns its buffered
// channel. A topic exists exactly as long as it has at least one subscriber.
//
// Examples:
//
//	b := NewBroker()
//	ch := b.Subscribe("orders")   // "orders" now exists with 1 subscriber
func (b *Broker) Subscribe(topic string) <-chan string {
	// TODO(candidate): create the channel, record it under topic, return it.
	panic("not implemented")
}

// CountSubscribers reports how many subscribers are listening on topic. A topic
// nobody subscribed to has 0 subscribers — asking about it must not create it.
//
// Examples:
//
//	b.Subscribe("orders"); b.Subscribe("orders")
//	b.CountSubscribers("orders")  => 2
//	b.CountSubscribers("unknown") => 0
func (b *Broker) CountSubscribers(topic string) int {
	// TODO(candidate): report the number of subscribers on topic.
	panic("not implemented")
}

// TotalSubscribers reports how many subscribers exist across every topic. A
// subscriber on two topics counts once per subscription.
//
// Examples:
//
//	b.Subscribe("orders"); b.Subscribe("orders"); b.Subscribe("shipping")
//	b.TotalSubscribers() => 3
func (b *Broker) TotalSubscribers() int {
	// TODO(candidate): sum the subscriber counts of every topic.
	panic("not implemented")
}

// Topics lists the topics that have at least one subscriber, sorted
// alphabetically. With no subscribers anywhere it returns an empty slice.
//
// Examples:
//
//	b.Subscribe("shipping"); b.Subscribe("orders")
//	b.Topics() => ["orders", "shipping"]
func (b *Broker) Topics() []string {
	// TODO(candidate): collect the topics that have subscribers, sorted.
	panic("not implemented")
}
