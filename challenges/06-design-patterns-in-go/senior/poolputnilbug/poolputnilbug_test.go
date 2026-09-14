package poolputnilbug

import "testing"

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
	if p.Created() != 1 {
		t.Errorf("Created = %d, want 1", p.Created())
	}
}

func TestPutNilIsIgnored(t *testing.T) {
	p := NewPool()

	p.Put(nil) // must not panic

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0: nil must not be parked", p.Idle())
	}
	if p.Rejected() != 1 {
		t.Errorf("Rejected = %d, want 1", p.Rejected())
	}
}

func TestGetAfterPutNilReturnsAUsableBuffer(t *testing.T) {
	p := NewPool()
	p.Put(nil)

	b := p.Get()
	if b == nil {
		t.Fatal("Get returned nil: the pool parked a nil buffer")
	}
	b.Data = append(b.Data, "payload"...)
	if string(b.Data) != "payload" {
		t.Errorf("Data = %q, want payload", b.Data)
	}
}

func TestDeferredPutOnAnErrorPath(t *testing.T) {
	p := NewPool()

	// The shape that produces this in real code: the caller defers the Put
	// before it knows whether it has a buffer.
	func() {
		var b *Buffer
		defer p.Put(b)
		// an earlier step failed, so b was never assigned
	}()

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0", p.Idle())
	}
	if got := p.Get(); got == nil {
		t.Error("Get returned nil after a deferred Put of a nil buffer")
	}
}

func TestForeignBufferIsRejected(t *testing.T) {
	mine, other := NewPool(), NewPool()

	mine.Put(other.Get())

	if mine.Idle() != 0 {
		t.Errorf("Idle = %d, want 0: a foreign buffer must not be parked", mine.Idle())
	}
	if mine.Rejected() != 1 {
		t.Errorf("Rejected = %d, want 1", mine.Rejected())
	}
}

func TestHandMadeBufferIsRejected(t *testing.T) {
	p := NewPool()

	p.Put(&Buffer{Data: []byte("hand made")})

	if p.Idle() != 0 {
		t.Errorf("Idle = %d, want 0", p.Idle())
	}
	if p.Rejected() != 1 {
		t.Errorf("Rejected = %d, want 1", p.Rejected())
	}
}

func TestForeignBufferDoesNotReachTheNextBorrower(t *testing.T) {
	mine, other := NewPool(), NewPool()

	foreign := other.Get()
	foreign.Data = append(foreign.Data, "other pool's data"...)
	mine.Put(foreign)

	got := mine.Get()
	if got == foreign {
		t.Fatal("a borrower of this pool received another pool's buffer")
	}
	if len(got.Data) != 0 {
		t.Errorf("Data = %q, want empty", got.Data)
	}
}

func TestOwnedBufferIsAccepted(t *testing.T) {
	p := NewPool()

	p.Put(p.Get())

	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1", p.Idle())
	}
	if p.Rejected() != 0 {
		t.Errorf("Rejected = %d, want 0", p.Rejected())
	}
}

func TestPutResetsTheBuffer(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = append(b.Data, "secret"...)

	p.Put(b)

	if next := p.Get(); len(next.Data) != 0 {
		t.Errorf("Data = %q, want empty", next.Data)
	}
}

func TestPutKeepsCapacity(t *testing.T) {
	p := NewPool()
	b := p.Get()
	b.Data = append(b.Data, make([]byte, 512)...)
	grown := cap(b.Data)

	p.Put(b)

	if back := p.Get(); cap(back.Data) != grown {
		t.Errorf("cap = %d, want %d", cap(back.Data), grown)
	}
}

func TestPutKeepsOwnership(t *testing.T) {
	p := NewPool()
	b := p.Get()

	p.Put(b)
	back := p.Get()

	if !p.Owns(back) {
		t.Error("a buffer lost its owner in the Put/Get cycle")
	}
	p.Put(back)
	if p.Rejected() != 0 {
		t.Errorf("Rejected = %d, want 0: the pool refused its own buffer", p.Rejected())
	}
}

func TestWithBorrowsAndReturns(t *testing.T) {
	p := NewPool()

	p.With(func(b *Buffer) { b.Data = append(b.Data, "x"...) })

	if p.Idle() != 1 {
		t.Errorf("Idle = %d, want 1", p.Idle())
	}
	if p.Rejected() != 0 {
		t.Errorf("Rejected = %d, want 0", p.Rejected())
	}
}

func TestMixedTrafficKeepsThePoolUsable(t *testing.T) {
	p, other := NewPool(), NewPool()

	for range 50 {
		p.Put(nil)
		p.Put(other.Get())
		p.With(func(b *Buffer) { b.Data = append(b.Data, 'x') })
	}

	for range 50 {
		b := p.Get()
		if b == nil {
			t.Fatal("Get returned nil")
		}
		if !p.Owns(b) {
			t.Fatal("Get returned a buffer this pool does not own")
		}
	}
	if p.Rejected() != 100 {
		t.Errorf("Rejected = %d, want 100", p.Rejected())
	}
}
