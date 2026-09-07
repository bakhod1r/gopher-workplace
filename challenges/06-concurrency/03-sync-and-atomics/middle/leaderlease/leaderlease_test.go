package leaderlease

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

// clock is a fake clock that many goroutines may read at once.
type clock struct{ nanos atomic.Int64 }

func newClock() *clock {
	c := &clock{}
	c.nanos.Store(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano())
	return c
}

func (c *clock) Now() time.Time          { return time.Unix(0, c.nanos.Load()).UTC() }
func (c *clock) Advance(d time.Duration) { c.nanos.Add(int64(d)) }

const ttl = 30 * time.Second

func TestAcquireAndHolder(t *testing.T) {
	c := newClock()
	l := NewLease(ttl, c.Now)

	if node, ok := l.Holder(); ok {
		t.Fatalf("Holder() = %q, %v on a fresh lease, want \"\", false", node, ok)
	}

	if !l.Acquire("a") {
		t.Fatal("Acquire(\"a\") = false on a free lease")
	}
	if node, ok := l.Holder(); !ok || node != "a" {
		t.Fatalf("Holder() = %q, %v, want \"a\", true", node, ok)
	}

	if l.Acquire("b") {
		t.Fatal("Acquire(\"b\") = true while a holds a live lease — two leaders")
	}
	if !l.Acquire("a") {
		t.Fatal("Acquire(\"a\") = false for the node that already holds the lease")
	}
}

func TestLeaseExpires(t *testing.T) {
	c := newClock()
	l := NewLease(ttl, c.Now)

	l.Acquire("a")

	c.Advance(ttl - time.Second)
	if node, ok := l.Holder(); !ok || node != "a" {
		t.Fatalf("Holder() = %q, %v one second before expiry, want \"a\", true", node, ok)
	}
	if l.Acquire("b") {
		t.Fatal("Acquire(\"b\") = true before a's lease expired")
	}

	c.Advance(2 * time.Second)
	if node, ok := l.Holder(); ok {
		t.Fatalf("Holder() = %q, %v after the ttl elapsed, want \"\", false", node, ok)
	}
	if !l.Acquire("b") {
		t.Fatal("Acquire(\"b\") = false after a's lease expired — a crashed node has " +
			"blocked the cluster forever")
	}
	if node, _ := l.Holder(); node != "b" {
		t.Fatalf("Holder() = %q, want \"b\"", node)
	}
}

func TestRenew(t *testing.T) {
	c := newClock()
	l := NewLease(ttl, c.Now)

	l.Acquire("a")

	c.Advance(ttl - time.Second)
	if !l.Renew("a") {
		t.Fatal("Renew(\"a\") = false for the live holder")
	}
	if l.Renew("b") {
		t.Fatal("Renew(\"b\") = true for a node that never held the lease")
	}

	// The renewal reset the full ttl, so a is still leader well past the
	// original expiry.
	c.Advance(ttl - time.Second)
	if node, ok := l.Holder(); !ok || node != "a" {
		t.Fatalf("Holder() = %q, %v after a renewal, want \"a\", true — Renew must "+
			"extend by a full ttl from now", node, ok)
	}

	// Once it has lapsed, the old holder must re-acquire rather than renew.
	c.Advance(2 * ttl)
	if l.Renew("a") {
		t.Fatal("Renew(\"a\") = true after the lease expired — the cluster may have " +
			"elected someone else in the meantime")
	}
}

func TestRelease(t *testing.T) {
	c := newClock()
	l := NewLease(ttl, c.Now)

	l.Acquire("a")

	l.Release("b")
	if node, ok := l.Holder(); !ok || node != "a" {
		t.Fatalf("Holder() = %q, %v after a non-holder released, want \"a\", true", node, ok)
	}

	l.Release("a")
	if _, ok := l.Holder(); ok {
		t.Fatal("the lease is still held after its holder released it")
	}
	if !l.Acquire("b") {
		t.Fatal("Acquire(\"b\") = false on a released lease")
	}
}

// TestOnlyOneLeaderUnderContention is the graded constraint: the whole cluster
// campaigns at once, over and over, and there must never be two winners in a
// term. Run with -race.
func TestOnlyOneLeaderUnderContention(t *testing.T) {
	const (
		nodes = 64
		terms = 200
	)

	c := newClock()
	l := NewLease(ttl, c.Now)

	for term := 0; term < terms; term++ {
		var winners atomic.Int64
		var wg sync.WaitGroup

		start := make(chan struct{})
		for n := 0; n < nodes; n++ {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				<-start
				if l.Acquire(fmt.Sprintf("node-%d", n)) {
					winners.Add(1)
				}
			}(n)
		}

		close(start)

		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(waitLimit):
			t.Fatalf("term %d: the campaign did not finish", term)
		}

		if got := winners.Load(); got != 1 {
			t.Fatalf("term %d: %d nodes won the lease, want exactly 1", term, got)
		}

		// The term ends: the leader's lease lapses and everyone campaigns again.
		c.Advance(ttl + time.Second)
	}
}

// TestConcurrentHolderReads keeps the read path honest while the leadership
// changes underneath it.
func TestConcurrentHolderReads(t *testing.T) {
	const readers = 32

	c := newClock()
	l := NewLease(ttl, c.Now)
	l.Acquire("a")

	stop := make(chan struct{})
	var wg sync.WaitGroup

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if node, ok := l.Holder(); ok && node == "" {
					t.Error("Holder() reported a live lease with no holder")
					return
				}
			}
		}()
	}

	for i := 0; i < 500; i++ {
		l.Renew("a")
		c.Advance(time.Second)
	}
	close(stop)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the readers stalled — Holder is holding a lock it never releases")
	}
}
