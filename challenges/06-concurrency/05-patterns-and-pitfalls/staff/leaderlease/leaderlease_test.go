package leaderlease

import (
	"sync"
	"testing"
	"time"
)

// clock is a hand-driven clock so the tests do not depend on wall time.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock {
	return &clock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestLeaderRunsWhileTheLeaseHolds(t *testing.T) {
	c := newClock()
	l := NewLeader(30*time.Second, c.Now)

	runs := 0
	for i := 0; i < 3; i++ {
		c.advance(5 * time.Second)
		if !l.Do(func() { runs++ }) {
			t.Fatalf("iteration %d: the job did not run although the lease was valid", i)
		}
	}
	if runs != 3 {
		t.Fatalf("the job ran %d times, want 3", runs)
	}
}

func TestRenewalExtendsTheLease(t *testing.T) {
	c := newClock()
	l := NewLeader(30*time.Second, c.Now)

	c.advance(25 * time.Second)
	if !l.Renew(func() bool { return true }) {
		t.Fatal("Renew() = false, want true")
	}
	c.advance(20 * time.Second) // 45s in, but renewed at 25s

	runs := 0
	if !l.Do(func() { runs++ }) {
		t.Fatal("the job did not run although the lease had been renewed")
	}
	if runs != 1 {
		t.Fatalf("the job ran %d times, want 1", runs)
	}
}

// TestExpiredLeaseStopsTheJob is the discriminator: renewals stopped — the
// network partitioned, or the store rejected the renewal — and another node has
// already taken over.
func TestExpiredLeaseStopsTheJob(t *testing.T) {
	c := newClock()
	l := NewLeader(30*time.Second, c.Now)

	if l.Renew(func() bool { return false }) {
		t.Fatal("Renew() = true although the renewal failed")
	}
	c.advance(31 * time.Second)

	runs := 0
	if l.Do(func() { runs++ }) {
		t.Fatal("the job ran after the lease expired — there are now two leaders " +
			"compacting the same data")
	}
	if runs != 0 {
		t.Fatalf("the job ran %d times after the lease expired, want 0", runs)
	}
}

// TestBoundaryIsTheExpiry pins the moment the lease stops being valid.
func TestBoundaryIsTheExpiry(t *testing.T) {
	c := newClock()
	l := NewLeader(30*time.Second, c.Now)

	c.advance(29 * time.Second)
	if !l.Do(func() {}) {
		t.Fatal("the job did not run one second before the lease expired")
	}

	c.advance(2 * time.Second) // now past the expiry
	if l.Do(func() {}) {
		t.Fatal("the job ran after the lease had expired")
	}
}

// TestRecoveredLeaseResumesWork keeps a recovered leader useful.
func TestRecoveredLeaseResumesWork(t *testing.T) {
	c := newClock()
	l := NewLeader(30*time.Second, c.Now)

	c.advance(31 * time.Second)
	if l.Do(func() {}) {
		t.Fatal("the job ran with an expired lease")
	}

	if !l.Renew(func() bool { return true }) {
		t.Fatal("Renew() = false, want true")
	}
	if !l.Do(func() {}) {
		t.Fatal("the job did not run after the lease was renewed")
	}
	if got := l.Renewals(); got != 1 {
		t.Fatalf("Renewals() = %d, want 1", got)
	}
}
