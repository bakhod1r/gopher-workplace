package poolgrowbug

import "testing"

func TestPutKeepsSmallBuffer(t *testing.T) {
	p := NewBufPool()
	b := p.Get()
	*b = append(*b, make([]byte, 100)...)
	p.Put(b)
	if p.Kept() != 1 {
		t.Errorf("Kept = %d, want 1 — an ordinary buffer must be recycled", p.Kept())
	}
}

func TestPutDropsOversizedBuffer(t *testing.T) {
	p := NewBufPool()
	b := p.Get()
	*b = append(*b, make([]byte, 1<<20)...)
	p.Put(b)
	if p.Kept() != 0 {
		t.Errorf("Kept = %d, want 0 — a 1 MiB buffer must not be pinned in the pool", p.Kept())
	}
}

func TestPutKeepsBufferAtTheLimit(t *testing.T) {
	p := NewBufPool()
	b := make([]byte, 0, MaxKeep)
	p.Put(&b)
	if p.Kept() != 1 {
		t.Errorf("Kept = %d, want 1 — MaxKeep itself is still worth keeping", p.Kept())
	}
}

func TestPutJustOverTheLimit(t *testing.T) {
	p := NewBufPool()
	b := make([]byte, 0, MaxKeep+1)
	p.Put(&b)
	if p.Kept() != 0 {
		t.Errorf("Kept = %d, want 0", p.Kept())
	}
}

func TestGetReturnsEmptyBuffer(t *testing.T) {
	p := NewBufPool()
	b := p.Get()
	*b = append(*b, 'x')
	p.Put(b)
	if got := p.Get(); len(*got) != 0 {
		t.Errorf("len = %d, want 0", len(*got))
	}
}
