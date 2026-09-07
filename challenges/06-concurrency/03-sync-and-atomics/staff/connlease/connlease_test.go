package connlease

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// gauge tracks concurrent holders and remembers the peak.
type gauge struct {
	cur  atomic.Int64
	peak atomic.Int64
}

func (g *gauge) enter() {
	n := g.cur.Add(1)
	for {
		peak := g.peak.Load()
		if n <= peak || g.peak.CompareAndSwap(peak, n) {
			return
		}
	}
}

func (g *gauge) leave() { g.cur.Add(-1) }

func TestGetAndPutRoundTrip(t *testing.T) {
	p := NewPool(2)

	a := p.Get()
	b := p.Get()
	if got := p.Available(); got != 0 {
		t.Fatalf("Available() = %d, want 0", got)
	}

	p.Put(a)
	p.Put(b)
	if got := p.Available(); got != 2 {
		t.Fatalf("Available() = %d, want 2", got)
	}
}

// TestDoublePutDoesNotCreateConnections is the discriminator: a caller returns
// the same lease twice, which its error handling does routinely.
func TestDoublePutDoesNotCreateConnections(t *testing.T) {
	p := NewPool(2)

	l := p.Get()
	p.Put(l)
	p.Put(l)

	if got := p.Available(); got != 2 {
		t.Fatalf("Available() = %d, want 2 — returning a lease twice created a "+
			"connection the database does not have", got)
	}
}

// TestCeilingHoldsUnderCarelessCallers is the consequence at scale.
func TestCeilingHoldsUnderCarelessCallers(t *testing.T) {
	const capacity, callers = 4, 2_000

	base := runtime.NumGoroutine()

	p := NewPool(capacity)
	var g gauge

	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			l := p.Get()
			g.enter()
			runtime.Gosched()
			g.leave()

			// The careless caller: returned in the error branch and again in the
			// deferred cleanup.
			p.Put(l)
			p.Put(l)
		}()
	}

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatal("the callers never finished")
	}

	if peak := g.peak.Load(); peak > capacity {
		t.Fatalf("%d connections were held at once against a capacity of %d — the "+
			"database starts refusing connections for every service", peak, capacity)
	}
	if got := p.Available(); got != capacity {
		t.Fatalf("Available() = %d, want %d", got, capacity)
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestWaitersAreWokenKeepsThePoolLive checks the fix did not stop signalling.
func TestWaitersAreWokenKeepsThePoolLive(t *testing.T) {
	p := NewPool(1)

	l := p.Get()

	got := make(chan *Lease, 1)
	go func() { got <- p.Get() }()

	time.Sleep(20 * time.Millisecond)
	p.Put(l)

	select {
	case l2 := <-got:
		if l2 == nil {
			t.Fatal("the waiter received no lease")
		}
		p.Put(l2)
	case <-time.After(waitLimit):
		t.Fatal("a waiter was never woken after a lease was returned")
	}
}

// TestSingleConnectionSerialises pins the tightest ceiling.
func TestSingleConnectionSerialises(t *testing.T) {
	const callers = 500

	p := NewPool(1)
	var g gauge

	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l := p.Get()
			g.enter()
			runtime.Gosched()
			g.leave()
			p.Put(l)
			p.Put(l)
		}()
	}
	wg.Wait()

	if peak := g.peak.Load(); peak > 1 {
		t.Fatalf("%d callers held the single connection at once", peak)
	}
}
