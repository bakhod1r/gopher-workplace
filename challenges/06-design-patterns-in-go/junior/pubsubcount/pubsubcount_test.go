package pubsubcount

import (
	"slices"
	"testing"
	"time"
)

func recv(t *testing.T, ch <-chan string) string {
	t.Helper()

	select {
	case msg := <-ch:
		return msg
	case <-time.After(time.Second):
		t.Fatal("no message arrived within a second: the subscription was never recorded")
		return ""
	}
}

func TestCountSubscribersPerTopic(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")
	b.Subscribe("orders")
	b.Subscribe("shipping")

	if got := b.CountSubscribers("orders"); got != 2 {
		t.Errorf("CountSubscribers(\"orders\") = %d, want 2", got)
	}
	if got := b.CountSubscribers("shipping"); got != 1 {
		t.Errorf("CountSubscribers(\"shipping\") = %d, want 1", got)
	}
}

func TestCountUnknownTopic(t *testing.T) {
	b := NewBroker()
	if got := b.CountSubscribers("nobody-here"); got != 0 {
		t.Errorf("CountSubscribers on an unsubscribed topic = %d, want 0", got)
	}
	if got := b.Topics(); len(got) != 0 {
		t.Errorf("Topics = %v, want none: counting a topic must not create it", got)
	}
}

func TestTotalSubscribers(t *testing.T) {
	b := NewBroker()
	if got := b.TotalSubscribers(); got != 0 {
		t.Errorf("TotalSubscribers on an empty broker = %d, want 0", got)
	}

	b.Subscribe("orders")
	b.Subscribe("orders")
	b.Subscribe("shipping")

	if got := b.TotalSubscribers(); got != 3 {
		t.Errorf("TotalSubscribers = %d, want 3 (2 + 1 across two topics)", got)
	}
}

func TestTopicsSorted(t *testing.T) {
	b := NewBroker()
	for _, topic := range []string{"shipping", "audit", "orders", "audit"} {
		b.Subscribe(topic)
	}

	got := b.Topics()
	want := []string{"audit", "orders", "shipping"}
	if !slices.Equal(got, want) {
		t.Errorf("Topics = %v, want %v (sorted, no duplicates)", got, want)
	}
}

func TestTopicsEmptyBroker(t *testing.T) {
	b := NewBroker()
	if got := b.Topics(); len(got) != 0 {
		t.Errorf("Topics = %v, want an empty slice", got)
	}
}

func TestSubscribeReturnsAWorkingChannel(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	b.Publish("orders", "42")

	if got := recv(t, ch); got != "42" {
		t.Errorf("received %q, want \"42\"", got)
	}
	if got := cap(ch); got != SubBuffer {
		t.Errorf("cap(channel) = %d, want %d", got, SubBuffer)
	}
}

func TestSubscribersOnTheSameTopicAreIndependent(t *testing.T) {
	b := NewBroker()
	a := b.Subscribe("orders")
	c := b.Subscribe("orders")

	if a == c {
		t.Fatal("Subscribe returned the same channel twice; each subscription needs its own")
	}

	b.Publish("orders", "hello")

	if got := recv(t, a); got != "hello" {
		t.Errorf("first subscriber received %q, want \"hello\"", got)
	}
	if got := recv(t, c); got != "hello" {
		t.Errorf("second subscriber received %q, want \"hello\"", got)
	}
}
