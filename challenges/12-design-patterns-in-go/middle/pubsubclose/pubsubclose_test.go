package pubsubclose

import (
	"errors"
	"testing"
)

func drain(t *testing.T, ch <-chan string) []string {
	t.Helper()
	var got []string
	for msg := range ch {
		got = append(got, msg)
	}
	return got
}

func TestSubscribeThenPublish(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	n, err := b.Publish("orders", "42")
	if err != nil {
		t.Fatalf("Publish err = %v, want nil", err)
	}
	if n != 1 {
		t.Errorf("Publish n = %d, want 1", n)
	}
	if msg := <-ch; msg != "42" {
		t.Errorf("msg = %q, want %q", msg, "42")
	}
}

func TestPublishFansOut(t *testing.T) {
	b := NewBroker()
	a := b.Subscribe("orders")
	c := b.Subscribe("orders")

	n, err := b.Publish("orders", "x")
	if err != nil {
		t.Fatalf("Publish err = %v, want nil", err)
	}
	if n != 2 {
		t.Errorf("Publish n = %d, want 2", n)
	}
	if <-a != "x" || <-c != "x" {
		t.Error("both subscribers must receive the message")
	}
}

func TestPublishToUnknownTopic(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")

	n, err := b.Publish("shipments", "x")
	if err != nil {
		t.Fatalf("Publish err = %v, want nil", err)
	}
	if n != 0 {
		t.Errorf("Publish n = %d, want 0", n)
	}
}

func TestTopicsAreIsolated(t *testing.T) {
	b := NewBroker()
	orders := b.Subscribe("orders")
	ships := b.Subscribe("shipments")

	if _, err := b.Publish("orders", "o1"); err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	b.Close()

	if got := drain(t, orders); len(got) != 1 || got[0] != "o1" {
		t.Errorf("orders = %v, want [o1]", got)
	}
	if got := drain(t, ships); len(got) != 0 {
		t.Errorf("shipments = %v, want none", got)
	}
}

func TestCloseClosesSubscribers(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	b.Close()

	if _, ok := <-ch; ok {
		t.Error("channel must be closed after Close")
	}
	if !b.Closed() {
		t.Error("Closed() = false, want true")
	}
}

func TestCloseKeepsBufferedMessages(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	if _, err := b.Publish("orders", "a"); err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	if _, err := b.Publish("orders", "b"); err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	b.Close()

	got := drain(t, ch)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("drained = %v, want [a b]: buffered messages survive Close", got)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")
	b.Subscribe("shipments")

	b.Close()
	b.Close() // must not panic: no channel may be closed twice
}

func TestPublishAfterClose(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")

	b.Close()

	n, err := b.Publish("orders", "late")
	if !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
	if n != 0 {
		t.Errorf("n = %d, want 0", n)
	}
}

func TestSubscribeAfterCloseReturnsClosedChannel(t *testing.T) {
	b := NewBroker()
	b.Close()

	late := b.Subscribe("orders")
	if _, ok := <-late; ok {
		t.Error("a late subscriber must get an already closed channel")
	}
}

func TestLateSubscriberIsNotClosedTwice(t *testing.T) {
	b := NewBroker()
	b.Close()

	b.Subscribe("orders")
	b.Close() // must not panic on the late subscriber's channel
}

func TestSubscriberChannelIsBuffered(t *testing.T) {
	b := NewBroker()
	ch := b.Subscribe("orders")

	// Nobody is receiving; SubBuffer sends must not deadlock.
	for range SubBuffer {
		if _, err := b.Publish("orders", "x"); err != nil {
			t.Fatalf("Publish err = %v", err)
		}
	}
	if len(ch) != SubBuffer {
		t.Errorf("buffered = %d, want %d", len(ch), SubBuffer)
	}
}

func TestClosedIsFalseInitially(t *testing.T) {
	if NewBroker().Closed() {
		t.Error("a fresh broker must not be closed")
	}
}
