package pubsubdropbug

import (
	"errors"
	"testing"
	"time"
)

// publishWithin publishes in a goroutine and fails if it has not returned within
// d — a publisher that waits for a subscriber would otherwise hang the suite.
func publishWithin(t *testing.T, b *Broker, topic, msg string, d time.Duration) Stats {
	t.Helper()

	type result struct {
		st  Stats
		err error
	}
	ch := make(chan result, 1)
	go func() {
		st, err := b.Publish(topic, msg)
		ch <- result{st, err}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			t.Fatalf("Publish err = %v, want nil", r.err)
		}
		return r.st
	case <-time.After(d):
		t.Fatal("Publish did not return: the publisher is waiting for a subscriber")
		return Stats{}
	}
}

func fill(t *testing.T, b *Broker, topic string) {
	t.Helper()
	for range SubBuffer {
		if _, err := b.Publish(topic, "fill"); err != nil {
			t.Fatalf("Publish err = %v", err)
		}
	}
}

func TestPublishDelivers(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("metrics")

	st := publishWithin(t, b, "metrics", "1", time.Second)

	if st.Delivered != 1 || st.Dropped != 0 {
		t.Errorf("stats = %+v, want {Delivered:1 Dropped:0}", st)
	}
	if msg := <-s.C; msg != "1" {
		t.Errorf("msg = %q, want %q", msg, "1")
	}
}

func TestPublishFansOut(t *testing.T) {
	b := NewBroker()
	first := b.Subscribe("metrics")
	second := b.Subscribe("metrics")

	st := publishWithin(t, b, "metrics", "1", time.Second)

	if st.Delivered != 2 {
		t.Errorf("Delivered = %d, want 2", st.Delivered)
	}
	if <-first.C != "1" || <-second.C != "1" {
		t.Error("both subscribers must receive")
	}
}

func TestPublishToUnknownTopic(t *testing.T) {
	b := NewBroker()
	b.Subscribe("metrics")

	st := publishWithin(t, b, "audit", "1", time.Second)

	if st.Delivered != 0 || st.Dropped != 0 {
		t.Errorf("stats = %+v, want zero", st)
	}
}

func TestFullBufferDropsInsteadOfBlocking(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("metrics")
	fill(t, b, "metrics") // nobody is receiving

	st := publishWithin(t, b, "metrics", "overflow", 500*time.Millisecond)

	if st.Delivered != 0 || st.Dropped != 1 {
		t.Errorf("stats = %+v, want {Delivered:0 Dropped:1}", st)
	}
	if s.Dropped() != 1 {
		t.Errorf("sub Dropped = %d, want 1", s.Dropped())
	}
	if s.Backlog() != SubBuffer {
		t.Errorf("Backlog = %d, want %d: the queued messages must be untouched", s.Backlog(), SubBuffer)
	}
}

func TestSlowSubscriberDoesNotStallTheOthers(t *testing.T) {
	b := NewBroker()
	stalled := b.Subscribe("metrics")
	fill(t, b, "metrics")

	// A second subscriber joins with an empty buffer.
	healthy := b.Subscribe("metrics")

	st := publishWithin(t, b, "metrics", "x", 500*time.Millisecond)

	if st.Delivered != 1 || st.Dropped != 1 {
		t.Errorf("stats = %+v, want {Delivered:1 Dropped:1}", st)
	}
	if msg := <-healthy.C; msg != "x" {
		t.Errorf("healthy subscriber got %q, want x", msg)
	}
	if stalled.Dropped() != 1 {
		t.Errorf("stalled Dropped = %d, want 1", stalled.Dropped())
	}
}

func TestPublisherKeepsRunningWhileASubscriberIsStalled(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("metrics")
	fill(t, b, "metrics")

	for i := range 100 {
		st := publishWithin(t, b, "metrics", "x", 500*time.Millisecond)
		if st.Dropped != 1 {
			t.Fatalf("publish %d: Dropped = %d, want 1", i, st.Dropped)
		}
	}

	if s.Dropped() != 100 {
		t.Errorf("Dropped = %d, want 100", s.Dropped())
	}
}

func TestDrainingLetsDeliveryResume(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("metrics")
	fill(t, b, "metrics")

	publishWithin(t, b, "metrics", "dropped", 500*time.Millisecond)
	<-s.C // the subscriber catches up by one

	st := publishWithin(t, b, "metrics", "again", 500*time.Millisecond)
	if st.Delivered != 1 {
		t.Errorf("Delivered = %d, want 1 once there is room again", st.Delivered)
	}
	if s.Dropped() != 1 {
		t.Errorf("Dropped = %d, want 1", s.Dropped())
	}
}

func TestDropCountersArePerSubscription(t *testing.T) {
	b := NewBroker()
	slow := b.Subscribe("metrics")
	fill(t, b, "metrics")
	fast := b.Subscribe("metrics")

	publishWithin(t, b, "metrics", "x", 500*time.Millisecond)

	if slow.Dropped() != 1 {
		t.Errorf("slow Dropped = %d, want 1", slow.Dropped())
	}
	if fast.Dropped() != 0 {
		t.Errorf("fast Dropped = %d, want 0", fast.Dropped())
	}
}

func TestPublishAfterClose(t *testing.T) {
	b := NewBroker()
	b.Subscribe("metrics")
	b.Close()

	st, err := b.Publish("metrics", "x")
	if !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
	if st.Delivered != 0 || st.Dropped != 0 {
		t.Errorf("stats = %+v, want zero", st)
	}
}

func TestMessagesKeepTheirOrder(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("metrics")

	for _, m := range []string{"1", "2", "3"} {
		publishWithin(t, b, "metrics", m, time.Second)
	}

	for _, want := range []string{"1", "2", "3"} {
		if got := <-s.C; got != want {
			t.Errorf("msg = %q, want %q", got, want)
		}
	}
}
