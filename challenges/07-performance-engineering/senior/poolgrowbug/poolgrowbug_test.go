package poolgrowbug

import "testing"

func TestPutRetainsSmallBuffers(t *testing.T) {
	p := &BufferPool{}
	p.Put(make([]byte, 0, 64))
	if p.Len() != 1 {
		t.Errorf("Len = %d, want 1 — a small buffer must be retained", p.Len())
	}
}

func TestPutDropsOversizedBuffers(t *testing.T) {
	p := &BufferPool{}
	p.Put(make([]byte, 0, MaxRetainedCap+1))
	if p.Len() != 0 {
		t.Errorf("Len = %d, want 0 — a buffer over MaxRetainedCap must not be retained", p.Len())
	}
}

func TestPutKeepsBufferAtTheLimit(t *testing.T) {
	p := &BufferPool{}
	p.Put(make([]byte, 0, MaxRetainedCap))
	if p.Len() != 1 {
		t.Errorf("Len = %d, want 1 — MaxRetainedCap itself is still retained", p.Len())
	}
}

func TestOneSpikeDoesNotInflateThePool(t *testing.T) {
	p := &BufferPool{}
	for i := 0; i < 100; i++ {
		Handle(p, 32)
	}
	Handle(p, 1<<20) // one oversized request
	for i := 0; i < 100; i++ {
		Handle(p, 32)
	}
	if got := p.RetainedBytes(); got > 8*MaxRetainedCap {
		t.Errorf("RetainedBytes = %d, want at most %d — the spike buffer is pinned in the pool", got, 8*MaxRetainedCap)
	}
}

func TestHandleStillWorks(t *testing.T) {
	p := &BufferPool{}
	if got := Handle(p, 10); got != 10 {
		t.Errorf("Handle = %d, want 10", got)
	}
	if got := Handle(p, 7); got != 7 {
		t.Errorf("Handle = %d, want 7", got)
	}
}
