package poolretaingrowbug

import (
	"sync"
	"testing"
)

func TestGetAndPut(t *testing.T) {
	p := NewPool()
	b := p.Get()

	p.Put(b)

	if p.Idle() != 1 {
		t.Fatalf("Idle = %d, want 1", p.Idle())
	}
	if again := p.Get(); again != b {
		t.Error("Get did not reuse the parked buffer")
	}
}

func TestPutResets(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = append(b.Data, "payload"...)

	p.Put(b)

	if next := p.Get(); len(next.Data) != 0 {
		t.Errorf("Data = %q, want empty", next.Data)
	}
}

func TestPutNilIsIgnored(t *testing.T) {
	p := NewPool()

	p.Put(nil)

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0", p.Idle())
	}
	if p.Discards() != 0 {
		t.Errorf("Discards = %d, want 0: nil is not a discard", p.Discards())
	}
}

func TestOrdinaryBuffersAreKept(t *testing.T) {
	p := NewPool()

	p.With(func(b *Buffer) { b.Data = append(b.Data, make([]byte, 1024)...) })

	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1: an ordinary buffer must be pooled", p.Idle())
	}
	if p.Discards() != 0 {
		t.Errorf("Discards = %d, want 0", p.Discards())
	}
}

func TestBufferAtTheLimitIsKept(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = make([]byte, 0, MaxRetain)

	p.Put(b)

	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1: exactly MaxRetain is still worth keeping", p.Idle())
	}
}

func TestOversizedBufferIsDropped(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = make([]byte, 0, 8<<20) // an 8 MiB one-off

	p.Put(b)

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0: an oversized buffer must not be parked", p.Idle())
	}
	if p.Discards() != 1 {
		t.Errorf("Discards = %d, want 1", p.Discards())
	}
}

func TestDroppedBufferIsNotHandedOut(t *testing.T) {
	p := NewPool()
	huge := p.Get()
	huge.Data = make([]byte, 0, 8<<20)
	p.Put(huge)

	next := p.Get()
	if next == huge {
		t.Error("a dropped buffer came back out of the pool")
	}
	if cap(next.Data) > MaxRetain {
		t.Errorf("cap = %d, want at most %d", cap(next.Data), MaxRetain)
	}
}

// The difficulty dial: a long tail of large requests must not leave the process
// holding their peak. Whatever the pool retains stays retained for the life of
// the process, so the ceiling is on RetainedBytes, not on any one buffer.
func TestRetainedMemoryStaysBounded(t *testing.T) {
	const (
		requests = 200
		ceiling  = 8 * MaxRetain // generous: a handful of ordinary buffers
	)

	p := NewPool()

	for i := range requests {
		size := 4 << 10 // the ordinary case
		if i%20 == 0 {
			size = 4 << 20 // the occasional 4 MiB export
		}
		p.With(func(b *Buffer) {
			b.Data = append(b.Data, make([]byte, size)...)
		})
	}

	if got := p.RetainedBytes(); got > ceiling {
		t.Errorf("the pool retains %d bytes after %d requests, want at most %d: oversized buffers must not be kept",
			got, requests, ceiling)
	}
}

func TestEveryParkedBufferIsWithinTheLimit(t *testing.T) {
	p := NewPool()

	for i := range 50 {
		size := 1 << 10
		if i%5 == 0 {
			size = 1 << 20
		}
		p.With(func(b *Buffer) { b.Data = append(b.Data, make([]byte, size)...) })
	}

	// Drain the pool and check each buffer.
	for p.Idle() > 0 {
		if b := p.Get(); cap(b.Data) > MaxRetain {
			t.Fatalf("a parked buffer has capacity %d, want at most %d", cap(b.Data), MaxRetain)
		}
	}
}

func TestWarmBorrowStillDoesNotAllocate(t *testing.T) {
	const ceiling = 0.0

	p := NewPool()
	p.With(func(b *Buffer) { b.Data = append(b.Data, make([]byte, 4096)...) })

	got := testing.AllocsPerRun(2000, func() {
		p.With(func(b *Buffer) { b.Data = append(b.Data, "payload"...) })
	})

	if got > ceiling {
		t.Errorf("a warm borrow allocates %.1f objects, want at most %.1f: ordinary buffers must still be pooled",
			got, ceiling)
	}
}

func TestOversizedTrafficDoesNotStopReuse(t *testing.T) {
	p := NewPool()

	for i := range 100 {
		size := 2 << 10
		if i%2 == 0 {
			size = 2 << 20
		}
		p.With(func(b *Buffer) { b.Data = append(b.Data, make([]byte, size)...) })
	}

	if p.Idle() == 0 {
		t.Error("the pool ended empty: ordinary buffers must still be retained")
	}
}

func TestConcurrentPuts(t *testing.T) {
	p := NewPool()

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				p.With(func(b *Buffer) {
					size := 512
					if i == 0 {
						size = 1 << 20
					}
					b.Data = append(b.Data, make([]byte, size)...)
				})
			}
		}()
	}
	wg.Wait()

	if got := p.RetainedBytes(); got > 16*MaxRetain {
		t.Errorf("retained %d bytes, want at most %d", got, 16*MaxRetain)
	}
}
