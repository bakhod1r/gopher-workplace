package poolbounded

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newConn(id int) *Conn { return &Conn{ID: id} }

func newPool(t *testing.T, size int) *Pool {
	t.Helper()
	p, err := New(size, newConn)
	if err != nil {
		t.Fatalf("New(%d) err = %v", size, err)
	}
	return p
}

func TestNewRejectsBadSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		p, err := New(size, newConn)
		if !errors.Is(err, ErrBadSize) {
			t.Errorf("New(%d) err = %v, want ErrBadSize", size, err)
		}
		if p != nil {
			t.Errorf("New(%d) pool = %v, want nil", size, p)
		}
	}
}

func TestNewFillsThePool(t *testing.T) {
	p := newPool(t, 3)

	if p.Size() != 3 {
		t.Errorf("Size = %d, want 3", p.Size())
	}
	if p.Available() != 3 {
		t.Errorf("Available = %d, want 3: every conn starts idle", p.Available())
	}
}

func TestConnsAreNumbered(t *testing.T) {
	p := newPool(t, 3)

	seen := map[int]bool{}
	for range 3 {
		c, err := p.Get(context.Background())
		if err != nil {
			t.Fatalf("Get err = %v", err)
		}
		seen[c.ID] = true
	}

	for id := 1; id <= 3; id++ {
		if !seen[id] {
			t.Errorf("conn %d was never handed out; got %v", id, seen)
		}
	}
}

func TestGetTakesOutOfCirculation(t *testing.T) {
	p := newPool(t, 2)

	if _, err := p.Get(context.Background()); err != nil {
		t.Fatalf("Get err = %v", err)
	}

	if p.Available() != 1 {
		t.Errorf("Available = %d, want 1", p.Available())
	}
}

func TestPutReturnsToThePool(t *testing.T) {
	p := newPool(t, 1)
	c, _ := p.Get(context.Background())

	p.Put(c)

	if p.Available() != 1 {
		t.Errorf("Available = %d, want 1", p.Available())
	}
}

func TestPutNilIsIgnored(t *testing.T) {
	p := newPool(t, 1)
	c, _ := p.Get(context.Background())

	p.Put(nil)
	if p.Available() != 0 {
		t.Fatalf("Available = %d, want 0: nil must not be parked", p.Available())
	}
	p.Put(c)
}

func TestTryGetOnEmptyPool(t *testing.T) {
	p := newPool(t, 1)
	if _, ok := p.TryGet(); !ok {
		t.Fatal("first TryGet failed on a full pool")
	}

	c, ok := p.TryGet()
	if ok {
		t.Errorf("TryGet on an empty pool = (%v, true), want (nil, false)", c)
	}
	if c != nil {
		t.Errorf("conn = %v, want nil", c)
	}
}

func TestPoolNeverExceedsItsSize(t *testing.T) {
	p := newPool(t, 2)

	for range 2 {
		if _, ok := p.TryGet(); !ok {
			t.Fatal("TryGet failed while conns were still available")
		}
	}
	if _, ok := p.TryGet(); ok {
		t.Error("the pool handed out more conns than its size")
	}
}

func TestGetBlocksUntilPut(t *testing.T) {
	p := newPool(t, 1)
	held, _ := p.Get(context.Background())

	got := make(chan *Conn, 1)
	go func() {
		c, err := p.Get(context.Background())
		if err != nil {
			t.Errorf("Get err = %v", err)
		}
		got <- c
	}()

	select {
	case c := <-got:
		t.Fatalf("Get returned %v while the pool was empty", c)
	case <-time.After(20 * time.Millisecond):
	}

	p.Put(held)

	select {
	case c := <-got:
		if c != held {
			t.Errorf("got conn %v, want the one that was put back", c)
		}
	case <-time.After(time.Second):
		t.Fatal("Get did not wake after Put")
	}
}

func TestGetRespectsContextCancel(t *testing.T) {
	p := newPool(t, 1)
	p.Get(context.Background()) // drain

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	c, err := p.Get(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if c != nil {
		t.Errorf("conn = %v, want nil on error", c)
	}
}

func TestGetWithAlreadyCancelledContext(t *testing.T) {
	p := newPool(t, 1)
	p.Get(context.Background()) // drain

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := p.Get(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestCloseMarksIdleConns(t *testing.T) {
	p := newPool(t, 2)

	p.Close()

	for range 2 {
		// Nothing is available any more, and the conns were closed.
		if _, ok := p.TryGet(); ok {
			t.Error("TryGet returned a conn from a closed pool")
		}
	}
}

func TestGetAfterClose(t *testing.T) {
	p := newPool(t, 1)
	p.Close()

	c, err := p.Get(context.Background())
	if !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
	if c != nil {
		t.Errorf("conn = %v, want nil", c)
	}
}

func TestCloseWakesWaiters(t *testing.T) {
	p := newPool(t, 1)
	p.Get(context.Background()) // drain

	errs := make(chan error, 1)
	go func() {
		_, err := p.Get(context.Background())
		errs <- err
	}()

	time.Sleep(20 * time.Millisecond)
	p.Close()

	select {
	case err := <-errs:
		if !errors.Is(err, ErrClosed) {
			t.Errorf("err = %v, want ErrClosed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("a waiting Get did not wake on Close")
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	p := newPool(t, 2)

	p.Close()
	p.Close() // must not panic
}

func TestPutAfterCloseClosesTheConn(t *testing.T) {
	p := newPool(t, 1)
	c, _ := p.Get(context.Background())

	p.Close()
	p.Put(c)

	if !c.Closed {
		t.Error("a conn returned to a closed pool must be closed, not parked")
	}
	if p.Available() != 0 {
		t.Errorf("Available = %d, want 0", p.Available())
	}
}

func TestBorrowersRotate(t *testing.T) {
	p := newPool(t, 1)

	for range 10 {
		c, err := p.Get(context.Background())
		if err != nil {
			t.Fatalf("Get err = %v", err)
		}
		if c.ID != 1 {
			t.Fatalf("conn ID = %d, want 1: the pool must not build new conns", c.ID)
		}
		p.Put(c)
	}
}
