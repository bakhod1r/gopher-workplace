package poolescapebug

import (
	"sync"
	"testing"
)

func TestGetAllocatesWhenEmpty(t *testing.T) {
	p := NewPool()

	b := p.Get()
	if b == nil {
		t.Fatal("Get returned nil")
	}
	if b.Uses != 1 {
		t.Errorf("Uses = %d, want 1", b.Uses)
	}
	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1", p.Created())
	}
}

func TestPutThenGetReturnsTheSameObject(t *testing.T) {
	p := NewPool()
	b := p.Get()

	p.Put(b)
	again := p.Get()

	if again != b {
		t.Error("Get returned a different object: the pooled buffer must be handed back, not copied")
	}
	if again.Uses != 2 {
		t.Errorf("Uses = %d, want 2", again.Uses)
	}
}

func TestPutThenGetIsClean(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = append(b.Data, "payload"...)

	p.Put(b)

	if next := p.Get(); len(next.Data) != 0 {
		t.Errorf("Data = %q, want empty", next.Data)
	}
}

func TestCapacitySurvivesTheCycle(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = append(b.Data, make([]byte, 4096)...)
	grown := cap(b.Data)

	p.Put(b)

	if back := p.Get(); cap(back.Data) != grown {
		t.Errorf("cap = %d, want %d: the pooled array must be handed back", cap(back.Data), grown)
	}
}

func TestGrowthReachesThePool(t *testing.T) {
	p := NewPool()

	// One borrower grows the buffer; the pool must be holding the grown array
	// afterwards, not the small one it started with.
	p.With(func(b *Buffer) {
		b.Data = append(b.Data, make([]byte, 8192)...)
	})

	back := p.Get()
	if cap(back.Data) < 8192 {
		t.Errorf("cap after a growing borrow = %d, want at least 8192: the growth never reached the pooled object", cap(back.Data))
	}
}

func TestSequentialBorrowsUseOneObject(t *testing.T) {
	p := NewPool()

	for range 1000 {
		p.With(func(b *Buffer) { b.Data = append(b.Data, 'x') })
	}

	if got := p.Created(); got != 1 {
		t.Errorf("Created = %d, want 1: a thousand sequential borrows need one buffer", got)
	}
	if got := p.Get().Uses; got != 1001 {
		t.Errorf("Uses = %d, want 1001: every borrow must land on the same object", got)
	}
}

func TestPutNilIsIgnored(t *testing.T) {
	p := NewPool()

	p.Put(nil)

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0", p.Idle())
	}
}

func TestIdleAccounting(t *testing.T) {
	p := NewPool()
	first, second := p.Get(), p.Get()

	p.Put(first)
	p.Put(second)

	if p.Idle() != 2 {
		t.Errorf("Idle = %d, want 2", p.Idle())
	}
	p.Get()
	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1", p.Idle())
	}
}

// The difficulty dial: a borrow-and-return cycle against a warm pool must not
// allocate. A pool that hands out a copy allocates once per request — exactly
// the cost it exists to remove.
func TestWarmBorrowDoesNotAllocate(t *testing.T) {
	const ceiling = 0.0

	p := NewPool()
	p.Put(p.Get()) // warm it up

	got := testing.AllocsPerRun(2000, func() {
		b := p.Get()
		p.Put(b)
	})

	if got > ceiling {
		t.Errorf("a warm Get/Put cycle allocates %.1f objects, want at most %.1f: the pool is handing out fresh objects",
			got, ceiling)
	}
}

func TestWarmBorrowWithWorkDoesNotAllocate(t *testing.T) {
	const ceiling = 0.0

	p := NewPool()
	p.With(func(b *Buffer) { b.Data = append(b.Data, make([]byte, 1024)...) })

	got := testing.AllocsPerRun(2000, func() {
		p.With(func(b *Buffer) {
			b.Data = append(b.Data, "request payload"...)
		})
	})

	if got > ceiling {
		t.Errorf("a warm borrow allocates %.1f objects, want at most %.1f", got, ceiling)
	}
}

func TestConcurrentBorrowsAreSafe(t *testing.T) {
	p := NewPool()

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				p.With(func(b *Buffer) { b.Data = append(b.Data, 'x') })
			}
		}()
	}
	wg.Wait()

	if p.Idle() == 0 {
		t.Error("the pool ended empty; every borrow must come back")
	}
}
