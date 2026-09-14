package poolreset

import (
	"errors"
	"testing"
)

func TestResetClearsData(t *testing.T) {
	b := &Buffer{Data: append(make([]byte, 0, 64), "hello"...)}

	b.Reset()

	if len(b.Data) != 0 {
		t.Errorf("len(Data) = %d, want 0", len(b.Data))
	}
}

func TestResetKeepsCapacity(t *testing.T) {
	b := &Buffer{Data: append(make([]byte, 0, 64), "hello"...)}

	b.Reset()

	if cap(b.Data) != 64 {
		t.Errorf("cap(Data) = %d, want 64: the capacity is what pooling is for", cap(b.Data))
	}
}

func TestResetClearsEveryField(t *testing.T) {
	b := &Buffer{
		Data:  []byte("x"),
		Owner: "req-1",
		Tags:  map[string]string{"user": "ada"},
		Errs:  []error{errors.New("boom")},
	}

	b.Reset()

	if b.Owner != "" {
		t.Errorf("Owner = %q, want empty", b.Owner)
	}
	if len(b.Tags) != 0 {
		t.Errorf("Tags = %v, want empty", b.Tags)
	}
	if len(b.Errs) != 0 {
		t.Errorf("Errs = %v, want empty", b.Errs)
	}
}

func TestResetIsIdempotent(t *testing.T) {
	b := &Buffer{Data: []byte("x"), Owner: "req-1"}

	b.Reset()
	b.Reset()

	if len(b.Data) != 0 || b.Owner != "" {
		t.Errorf("second Reset changed the buffer: %+v", b)
	}
}

func TestGetAllocatesWhenEmpty(t *testing.T) {
	p := NewPool()

	b := p.Get()

	if b == nil {
		t.Fatal("Get returned nil")
	}
	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1", p.Created())
	}
	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0", p.Idle())
	}
}

func TestPutThenGetReuses(t *testing.T) {
	p := NewPool()
	b := p.Get()

	p.Put(b)
	if p.Idle() != 1 {
		t.Fatalf("Idle = %d, want 1 after Put", p.Idle())
	}

	again := p.Get()
	if again != b {
		t.Error("Get did not reuse the parked buffer")
	}
	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1: reuse must not allocate", p.Created())
	}
}

func TestPutResetsTheBuffer(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Owner = "req-1"
	b.Data = append(b.Data, "secret"...)
	b.Tags = map[string]string{"user": "ada"}

	p.Put(b)

	next := p.Get()
	if next.Owner != "" || len(next.Data) != 0 || len(next.Tags) != 0 {
		t.Errorf("reused buffer is dirty: %+v", next)
	}
}

func TestDataOfANewBufferIsUsable(t *testing.T) {
	p := NewPool()

	b := p.Get()
	b.Data = append(b.Data, "abc"...)

	if string(b.Data) != "abc" {
		t.Errorf("Data = %q, want %q", b.Data, "abc")
	}
}

func TestGetIsLIFO(t *testing.T) {
	p := NewPool()
	first, second := p.Get(), p.Get()

	p.Put(first)
	p.Put(second)

	if got := p.Get(); got != second {
		t.Error("Get must hand back the most recently returned buffer first")
	}
}

func TestPutNilIsIgnored(t *testing.T) {
	p := NewPool()

	p.Put(nil)

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0: nil must not be parked", p.Idle())
	}
	if b := p.Get(); b == nil {
		t.Fatal("Get returned a nil buffer parked by Put(nil)")
	}
}

func TestReuseKeepsCapacityAcrossTheCycle(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = append(b.Data, make([]byte, 1024)...)
	grown := cap(b.Data)

	p.Put(b)
	back := p.Get()

	if cap(back.Data) != grown {
		t.Errorf("cap = %d, want %d: reuse must keep the grown capacity", cap(back.Data), grown)
	}
}

func TestWithBufferReturnsTheBuffer(t *testing.T) {
	p := NewPool()

	p.WithBuffer(func(b *Buffer) {
		b.Owner = "req-1"
		b.Data = append(b.Data, "x"...)
	})

	if p.Idle() != 1 {
		t.Fatalf("Idle = %d, want 1", p.Idle())
	}
	if b := p.Get(); b.Owner != "" || len(b.Data) != 0 {
		t.Errorf("buffer returned by WithBuffer is dirty: %+v", b)
	}
}

func TestWithBufferReturnsOnPanic(t *testing.T) {
	p := NewPool()

	func() {
		defer func() { _ = recover() }()
		p.WithBuffer(func(b *Buffer) {
			b.Owner = "req-1"
			panic("boom")
		})
	}()

	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1: a panicking caller must not drain the pool", p.Idle())
	}
}

func TestWithBufferReuses(t *testing.T) {
	p := NewPool()

	for range 5 {
		p.WithBuffer(func(b *Buffer) { b.Data = append(b.Data, 'x') })
	}

	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1: five sequential borrows need one buffer", p.Created())
	}
}
