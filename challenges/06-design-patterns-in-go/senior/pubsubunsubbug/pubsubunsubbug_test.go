package pubsubunsubbug

import (
	"errors"
	"testing"
)

func TestSubscribeThenPublish(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	n, err := b.Publish("orders", "42")
	if err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	if n != 1 {
		t.Errorf("delivered = %d, want 1", n)
	}
	if msg := <-s.C; msg != "42" {
		t.Errorf("msg = %q, want %q", msg, "42")
	}
}

func TestCount(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")
	b.Subscribe("orders")

	if got := b.Count("orders"); got != 2 {
		t.Errorf("Count = %d, want 2", got)
	}
	if got := b.Count("shipments"); got != 0 {
		t.Errorf("Count = %d, want 0", got)
	}
}

func TestUnsubscribeDropsTheCount(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	s.Unsubscribe()

	if got := b.Count("orders"); got != 0 {
		t.Errorf("Count = %d, want 0: an unsubscribed sub must not be counted", got)
	}
}

func TestPublishAfterUnsubscribeDeliversNothing(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	s.Unsubscribe()

	n, err := b.Publish("orders", "x")
	if err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	if n != 0 {
		t.Errorf("delivered = %d, want 0", n)
	}
}

func TestUnsubscribeClosesTheChannel(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	s.Unsubscribe()

	if _, ok := <-s.C; ok {
		t.Error("the subscription channel must be closed so a range loop ends")
	}
}

func TestUnsubscribeIsIdempotent(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	s.Unsubscribe()
	s.Unsubscribe() // must not panic, must not close twice

	if got := b.Count("orders"); got != 0 {
		t.Errorf("Count = %d, want 0", got)
	}
}

func TestUnsubscribeOneOfMany(t *testing.T) {
	b := NewBroker()
	first := b.Subscribe("orders")
	second := b.Subscribe("orders")
	third := b.Subscribe("orders")

	second.Unsubscribe()

	n, err := b.Publish("orders", "x")
	if err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	if n != 2 {
		t.Errorf("delivered = %d, want 2", n)
	}
	if b.Count("orders") != 2 {
		t.Errorf("Count = %d, want 2", b.Count("orders"))
	}
	if <-first.C != "x" || <-third.C != "x" {
		t.Error("the surviving subscribers must still receive")
	}
}

func TestUnsubscribeKeepsOrder(t *testing.T) {
	b := NewBroker()
	first := b.Subscribe("orders")
	second := b.Subscribe("orders")
	third := b.Subscribe("orders")

	second.Unsubscribe()
	if _, err := b.Publish("orders", "x"); err != nil {
		t.Fatalf("Publish err = %v", err)
	}

	if len(first.C) != 1 || len(third.C) != 1 {
		t.Errorf("backlogs = %d, %d, want 1, 1", len(first.C), len(third.C))
	}
	if len(second.C) != 0 {
		t.Errorf("the unsubscribed sub received %d messages, want 0", len(second.C))
	}
}

func TestUnsubscribeEveryoneEmptiesTheTopic(t *testing.T) {
	b := NewBroker()
	subs := []*Sub{b.Subscribe("orders"), b.Subscribe("orders")}

	for _, s := range subs {
		s.Unsubscribe()
	}

	if got := b.Count("orders"); got != 0 {
		t.Errorf("Count = %d, want 0", got)
	}
	n, err := b.Publish("orders", "x")
	if err != nil || n != 0 {
		t.Errorf("Publish = (%d, %v), want (0, nil)", n, err)
	}
}

func TestBrokerDoesNotRetainUnsubscribed(t *testing.T) {
	b := NewBroker()

	// A long-lived connection churn: subscribe and unsubscribe many times.
	for range 1000 {
		b.Subscribe("orders").Unsubscribe()
	}

	if got := b.Count("orders"); got != 0 {
		t.Fatalf("Count = %d, want 0", got)
	}
	if got := b.Retained("orders"); got != 0 {
		t.Errorf("broker still holds %d slots for a topic with no subscribers: churn leaks", got)
	}
}

func TestSubscribeAfterUnsubscribeStillWorks(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders").Unsubscribe()

	fresh := b.Subscribe("orders")
	n, err := b.Publish("orders", "x")
	if err != nil {
		t.Fatalf("Publish err = %v", err)
	}
	if n != 1 {
		t.Errorf("delivered = %d, want 1", n)
	}
	if <-fresh.C != "x" {
		t.Error("the new subscriber did not receive")
	}
}

func TestTopicsAreIndependent(t *testing.T) {
	b := NewBroker()
	orders := b.Subscribe("orders")
	ships := b.Subscribe("shipments")

	orders.Unsubscribe()

	if b.Count("shipments") != 1 {
		t.Errorf("shipments count = %d, want 1", b.Count("shipments"))
	}
	if n, _ := b.Publish("shipments", "s"); n != 1 {
		t.Errorf("delivered = %d, want 1", n)
	}
	if <-ships.C != "s" {
		t.Error("the other topic's subscriber did not receive")
	}
}

func TestUnsubscribeAfterClose(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	b.Close()
	s.Unsubscribe() // must not panic: Close already closed the channel

	if _, ok := <-s.C; ok {
		t.Error("channel must be closed")
	}
}

func TestPublishAfterClose(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")
	b.Close()

	if _, err := b.Publish("orders", "x"); !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
}

func TestSubscribeOnClosedBroker(t *testing.T) {
	b := NewBroker()
	b.Close()

	s := b.Subscribe("orders")
	if _, ok := <-s.C; ok {
		t.Error("a late subscriber must get a closed channel")
	}
	s.Unsubscribe() // must not panic
}
