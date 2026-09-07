package connpool

import (
	"sync"
	"sync/atomic"
	"testing"
)

// dialer builds a dial func that records how many connections it opened.
func dialer(opened *atomic.Int64) func(int) *Conn {
	return func(id int) *Conn {
		opened.Add(1)
		return &Conn{ID: id}
	}
}

func TestPoolGetPut(t *testing.T) {
	cases := []struct {
		name      string
		max       int
		gets      int
		puts      int
		wantMax   int
		wantDials int64
		wantIdle  int
		wantOpen  int
	}{
		{"single_get", 4, 1, 0, 4, 1, 0, 1},
		{"get_then_put", 4, 1, 1, 4, 1, 1, 1},
		{"reuses_idle", 4, 1, 1, 4, 1, 1, 1},
		{"two_checked_out", 4, 2, 0, 4, 2, 0, 2},
		{"up_to_the_limit", 2, 2, 2, 2, 2, 2, 2},
		{"max_clamped", 0, 1, 1, 1, 1, 1, 1},
		{"negative_max_clamped", -4, 1, 0, 1, 1, 0, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var opened atomic.Int64
			p := NewPool(tc.max, dialer(&opened))
			if got := p.Max(); got != tc.wantMax {
				t.Fatalf("Max() = %d, want %d", got, tc.wantMax)
			}

			var held []*Conn
			for i := 0; i < tc.gets; i++ {
				c, ok := p.Get()
				if !ok || c == nil {
					t.Fatalf("Get() #%d = %v, %v; want a connection", i, c, ok)
				}
				held = append(held, c)
			}
			for i := 0; i < tc.puts && i < len(held); i++ {
				p.Put(held[i])
			}

			if got := p.Dials(); got != tc.wantDials {
				t.Errorf("Dials() = %d, want %d", got, tc.wantDials)
			}
			if got := opened.Load(); got != tc.wantDials {
				t.Errorf("dial func ran %d times, want %d", got, tc.wantDials)
			}
			if got := p.Idle(); got != tc.wantIdle {
				t.Errorf("Idle() = %d, want %d", got, tc.wantIdle)
			}
			if got := p.Open(); got != tc.wantOpen {
				t.Errorf("Open() = %d, want %d", got, tc.wantOpen)
			}
		})
	}
}

func TestPoolReusesInsteadOfDialling(t *testing.T) {
	var opened atomic.Int64
	p := NewPool(4, dialer(&opened))

	for i := 0; i < 20; i++ {
		c, ok := p.Get()
		if !ok {
			t.Fatalf("Get() #%d reported closed", i)
		}
		p.Put(c)
	}
	if got := p.Dials(); got != 1 {
		t.Errorf("Dials() = %d, want 1 — the same connection should be reused", got)
	}
	if got := p.Idle(); got != 1 {
		t.Errorf("Idle() = %d, want 1", got)
	}
}

func TestPoolPutNilAndClose(t *testing.T) {
	var opened atomic.Int64
	p := NewPool(2, dialer(&opened))

	p.Put(nil)
	if got := p.Idle(); got != 0 {
		t.Errorf("Idle() after Put(nil) = %d, want 0", got)
	}

	c, ok := p.Get()
	if !ok {
		t.Fatal("Get() = false, want true")
	}
	p.Put(c)

	p.Close()
	p.Close() // idempotent
	if got := p.Idle(); got != 0 {
		t.Errorf("Idle() after Close = %d, want 0", got)
	}
	if got, ok := p.Get(); ok || got != nil {
		t.Errorf("Get() after Close = %v, %v; want nil, false", got, ok)
	}
}

// TestPoolNeverExceedsMax is the load test: many more goroutines than
// connections, each checking one out and back in. The pool must never dial
// more than max, and must never hand the same connection to two callers.
func TestPoolNeverExceedsMax(t *testing.T) {
	const max, workers, perWorker = 4, 40, 25
	var opened atomic.Int64
	p := NewPool(max, dialer(&opened))

	var inUse sync.Map // conn ID -> in use
	var done atomic.Int64

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				c, ok := p.Get()
				if !ok || c == nil {
					t.Errorf("Get() = %v, %v; want a connection", c, ok)
					return
				}
				if _, loaded := inUse.LoadOrStore(c.ID, true); loaded {
					t.Errorf("connection %d handed out to two callers at once", c.ID)
					return
				}
				if o := p.Open(); o > max {
					t.Errorf("Open() = %d, exceeds max %d", o, max)
				}
				inUse.Delete(c.ID)
				done.Add(1)
				p.Put(c)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got, want := done.Load(), int64(workers*perWorker); got != want {
		t.Errorf("completed %d checkouts, want %d", got, want)
	}
	if got := p.Dials(); got > max {
		t.Errorf("Dials() = %d, want at most %d", got, max)
	}
	if got := opened.Load(); got > int64(max) {
		t.Errorf("dial func ran %d times, want at most %d", got, max)
	}
	if got := p.Open(); got > max {
		t.Errorf("Open() = %d, want at most %d", got, max)
	}
}

// TestPoolCloseWakesWaiters parks callers against an exhausted pool and closes
// it: every waiter must return false instead of hanging.
func TestPoolCloseWakesWaiters(t *testing.T) {
	const max, waiters = 2, 16
	var opened atomic.Int64
	p := NewPool(max, dialer(&opened))

	for i := 0; i < max; i++ {
		if _, ok := p.Get(); !ok {
			t.Fatalf("priming Get() #%d = false, want true", i)
		}
	}

	var refused atomic.Int64
	var wg sync.WaitGroup
	wg.Add(waiters)
	for i := 0; i < waiters; i++ {
		go func() {
			defer wg.Done()
			c, ok := p.Get()
			if !ok {
				refused.Add(1)
			} else {
				p.Put(c)
			}
		}()
	}

	p.Close()
	wg.Wait()

	if got := refused.Load(); got != waiters {
		t.Errorf("%d waiters were refused, want %d", got, waiters)
	}
}
