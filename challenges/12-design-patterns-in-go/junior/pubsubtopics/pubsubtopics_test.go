package pubsubtopics

import (
	"testing"
	"time"
)

// recv takes one message from ch, failing the test if none arrives within a
// second rather than hanging the test binary.
func recv(t *testing.T, ch <-chan string) string {
	t.Helper()

	select {
	case msg := <-ch:
		return msg
	case <-time.After(time.Second):
		t.Fatal("no message arrived within a second: the publisher never delivered to this subscriber")
		return ""
	}
}

func TestPublishReachesSubscriber(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	if n := b.Publish("orders", "42"); n != 1 {
		t.Errorf("Publish delivered to %d subscribers, want 1", n)
	}
	if got := recv(t, ch); got != "42" {
		t.Errorf("received %q, want \"42\"", got)
	}
}

func TestEverySubscriberGetsItsOwnCopy(t *testing.T) {
	b := NewBroker()
	a := b.Subscribe("orders")
	c := b.Subscribe("orders")

	if n := b.Publish("orders", "hello"); n != 2 {
		t.Errorf("Publish delivered to %d subscribers, want 2", n)
	}
	if got := recv(t, a); got != "hello" {
		t.Errorf("first subscriber received %q, want \"hello\"", got)
	}
	if got := recv(t, c); got != "hello" {
		t.Errorf("second subscriber received %q, want \"hello\"", got)
	}
}

func TestSubscribeReturnsDistinctChannels(t *testing.T) {
	b := NewBroker()
	a := b.Subscribe("orders")
	c := b.Subscribe("orders")

	if a == c {
		t.Fatal("Subscribe returned the same channel twice; each subscription needs its own")
	}
}

func TestTopicsAreIsolated(t *testing.T) {
	b := NewBroker()
	orders := b.Subscribe("orders")
	shipping := b.Subscribe("shipping")

	b.Publish("orders", "o1")

	if got := recv(t, orders); got != "o1" {
		t.Errorf("orders received %q, want \"o1\"", got)
	}
	select {
	case msg := <-shipping:
		t.Errorf("shipping received %q, want nothing: topics must not leak into each other", msg)
	default:
	}
}

func TestPublishToUnknownTopic(t *testing.T) {
	b := NewBroker()
	if n := b.Publish("nobody-here", "x"); n != 0 {
		t.Errorf("Publish to an empty topic delivered to %d subscribers, want 0", n)
	}
}

func TestMessagesArriveInPublishOrder(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	for _, msg := range []string{"a", "b", "c"} {
		b.Publish("orders", msg)
	}

	for _, want := range []string{"a", "b", "c"} {
		if got := recv(t, ch); got != want {
			t.Errorf("received %q, want %q: a channel preserves publish order", got, want)
		}
	}
}

func TestSubscriberChannelIsBuffered(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	// Nobody is receiving; the buffer must absorb these publishes.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range SubBuffer {
			b.Publish("orders", "x")
		}
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked with an idle subscriber: the channel must have SubBuffer slots")
	}
	if got := cap(ch); got != SubBuffer {
		t.Errorf("cap(channel) = %d, want %d", got, SubBuffer)
	}
}

func TestSubscribeAfterPublishMissesEarlierMessages(t *testing.T) {
	b := NewBroker()
	b.Publish("orders", "early")

	ch := b.Subscribe("orders")
	select {
	case msg := <-ch:
		t.Errorf("late subscriber received %q, want nothing: there is no replay", msg)
	default:
	}

	b.Publish("orders", "late")
	if got := recv(t, ch); got != "late" {
		t.Errorf("received %q, want \"late\"", got)
	}
}
