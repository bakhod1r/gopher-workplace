package pubsubbuffer

import (
	"slices"
	"testing"
	"time"
)

func drainAvailable(s *Sub) []string {
	var got []string
	for {
		select {
		case m := <-s.C:
			got = append(got, m)
		default:
			return got
		}
	}
}

func TestSubscribeRecordsPolicyAndBuffer(t *testing.T) {
	b := NewBroker()

	s := b.Subscribe("prices", 2, DropOldest)

	if s.Policy() != DropOldest {
		t.Errorf("Policy = %v, want DropOldest", s.Policy())
	}
	if cap(s.C) != 2 {
		t.Errorf("cap(C) = %d, want 2", cap(s.C))
	}
}

func TestNegativeBufferIsZero(t *testing.T) {
	b := NewBroker()

	s := b.Subscribe("prices", -3, DropNewest)

	if cap(s.C) != 0 {
		t.Errorf("cap(C) = %d, want 0", cap(s.C))
	}
}

func TestPublishDelivers(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 2, DropNewest)

	st := b.Publish("prices", "1")

	if st.Delivered != 1 || st.Dropped != 0 {
		t.Errorf("stats = %+v, want {Delivered:1 Dropped:0}", st)
	}
	if m := <-s.C; m != "1" {
		t.Errorf("msg = %q, want %q", m, "1")
	}
}

func TestPublishToUnknownTopic(t *testing.T) {
	b := NewBroker()
	b.Subscribe("prices", 1, DropNewest)

	if st := b.Publish("orders", "1"); st.Delivered != 0 || st.Dropped != 0 {
		t.Errorf("stats = %+v, want zero", st)
	}
}

func TestPublishFansOutAcrossPolicies(t *testing.T) {
	b := NewBroker()
	fast := b.Subscribe("prices", 2, DropNewest)
	other := b.Subscribe("prices", 2, DropOldest)

	st := b.Publish("prices", "1")

	if st.Delivered != 2 {
		t.Errorf("Delivered = %d, want 2", st.Delivered)
	}
	if fast.Backlog() != 1 || other.Backlog() != 1 {
		t.Errorf("backlogs = %d, %d, want 1, 1", fast.Backlog(), other.Backlog())
	}
}

func TestBacklog(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 3, DropNewest)

	b.Publish("prices", "1")
	b.Publish("prices", "2")

	if s.Backlog() != 2 {
		t.Errorf("Backlog = %d, want 2", s.Backlog())
	}
	<-s.C
	if s.Backlog() != 1 {
		t.Errorf("Backlog = %d, want 1 after a receive", s.Backlog())
	}
}

func TestDropNewestKeepsTheOldest(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 2, DropNewest)

	b.Publish("prices", "1")
	b.Publish("prices", "2")
	st := b.Publish("prices", "3")

	if st.Delivered != 0 || st.Dropped != 1 {
		t.Errorf("stats = %+v, want {Delivered:0 Dropped:1}", st)
	}
	if got := drainAvailable(s); !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("received = %v, want [1 2]: the newest message is the one dropped", got)
	}
	if s.Dropped() != 1 {
		t.Errorf("Dropped = %d, want 1", s.Dropped())
	}
}

func TestDropOldestKeepsTheNewest(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 2, DropOldest)

	b.Publish("prices", "1")
	b.Publish("prices", "2")
	st := b.Publish("prices", "3")

	if st.Delivered != 1 || st.Dropped != 1 {
		t.Errorf("stats = %+v, want {Delivered:1 Dropped:1}", st)
	}
	if got := drainAvailable(s); !slices.Equal(got, []string{"2", "3"}) {
		t.Errorf("received = %v, want [2 3]: the oldest message is evicted", got)
	}
	if s.Dropped() != 1 {
		t.Errorf("Dropped = %d, want 1", s.Dropped())
	}
}

func TestDropOldestEvictsOnlyOnce(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 1, DropOldest)

	for _, m := range []string{"1", "2", "3", "4"} {
		b.Publish("prices", m)
	}

	if got := drainAvailable(s); !slices.Equal(got, []string{"4"}) {
		t.Errorf("received = %v, want [4]", got)
	}
	if s.Dropped() != 3 {
		t.Errorf("Dropped = %d, want 3", s.Dropped())
	}
}

func TestDropCountersArePerSubscription(t *testing.T) {
	b := NewBroker()
	slow := b.Subscribe("prices", 1, DropNewest)
	roomy := b.Subscribe("prices", 4, DropNewest)

	b.Publish("prices", "1")
	b.Publish("prices", "2")

	if slow.Dropped() != 1 {
		t.Errorf("slow.Dropped = %d, want 1", slow.Dropped())
	}
	if roomy.Dropped() != 0 {
		t.Errorf("roomy.Dropped = %d, want 0: a full neighbour must not affect it", roomy.Dropped())
	}
}

func TestBlockWaitsForRoom(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 1, Block)

	b.Publish("prices", "1") // fills the buffer

	done := make(chan Stats, 1)
	go func() { done <- b.Publish("prices", "2") }()

	select {
	case st := <-done:
		t.Fatalf("Publish returned %+v while the buffer was full", st)
	case <-time.After(20 * time.Millisecond):
	}

	if m := <-s.C; m != "1" {
		t.Fatalf("msg = %q, want %q", m, "1")
	}

	select {
	case st := <-done:
		if st.Delivered != 1 || st.Dropped != 0 {
			t.Errorf("stats = %+v, want {Delivered:1 Dropped:0}", st)
		}
	case <-time.After(time.Second):
		t.Fatal("Publish did not proceed after the subscriber received")
	}

	if m := <-s.C; m != "2" {
		t.Errorf("msg = %q, want %q", m, "2")
	}
	if s.Dropped() != 0 {
		t.Errorf("Dropped = %d, want 0: Block never drops", s.Dropped())
	}
}

func TestUnbufferedBlockNeedsAReceiver(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 0, Block)

	got := make(chan string, 1)
	go func() { got <- <-s.C }()

	st := b.Publish("prices", "1")

	if st.Delivered != 1 {
		t.Errorf("Delivered = %d, want 1", st.Delivered)
	}
	if m := <-got; m != "1" {
		t.Errorf("msg = %q, want %q", m, "1")
	}
}

func TestUnbufferedDropOldestDegradesToDropNewest(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("prices", 0, DropOldest)

	st := b.Publish("prices", "1")

	if st.Delivered != 0 || st.Dropped != 1 {
		t.Errorf("stats = %+v, want {Delivered:0 Dropped:1}: nothing to evict", st)
	}
	if s.Dropped() != 1 {
		t.Errorf("Dropped = %d, want 1", s.Dropped())
	}
}

func TestTopicsAreIndependent(t *testing.T) {
	b := NewBroker()
	prices := b.Subscribe("prices", 2, DropNewest)
	orders := b.Subscribe("orders", 2, DropNewest)

	b.Publish("prices", "p")

	if prices.Backlog() != 1 {
		t.Errorf("prices backlog = %d, want 1", prices.Backlog())
	}
	if orders.Backlog() != 0 {
		t.Errorf("orders backlog = %d, want 0", orders.Backlog())
	}
}
