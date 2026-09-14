package poolcapleakbug

import "testing"

func TestGetReturnsEmptyBufferWithRoom(t *testing.T) {
	p := NewPool(1024, 4)
	b := p.Get(10)
	if len(b) != 0 {
		t.Errorf("len(Get(10)) = %d, want 0", len(b))
	}
	if cap(b) < 10 {
		t.Errorf("cap(Get(10)) = %d, want at least 10", cap(b))
	}
}

func TestPutThenGetReusesTheBuffer(t *testing.T) {
	p := NewPool(1024, 4)
	b := make([]byte, 0, 64)
	p.Put(b)
	if p.Len() != 1 {
		t.Fatalf("Len = %d, want 1", p.Len())
	}
	got := p.Get(32)
	if cap(got) != 64 {
		t.Errorf("cap(Get(32)) = %d, want the pooled 64", cap(got))
	}
	if p.Len() != 0 {
		t.Errorf("Len after Get = %d, want 0", p.Len())
	}
}

func TestOversizedBufferIsNotRetained(t *testing.T) {
	p := NewPool(1024, 4)
	p.Put(make([]byte, 0, 1<<20))
	if p.Retained() != 0 {
		t.Errorf("Retained = %d, want 0 — a buffer larger than MaxCap (%d) was pinned in the pool", p.Retained(), p.MaxCap())
	}
	if p.Dropped() != 1 {
		t.Errorf("Dropped = %d, want 1", p.Dropped())
	}
}

func TestPoolHoldsAtMostMaxItems(t *testing.T) {
	p := NewPool(1024, 1)
	p.Put(make([]byte, 0, 8))
	p.Put(make([]byte, 0, 8))
	if p.Len() != 1 {
		t.Errorf("Len = %d, want 1 — the pool kept more buffers than MaxItems (%d)", p.Len(), p.MaxItems())
	}
	if p.Kept() != 1 {
		t.Errorf("Kept = %d, want 1", p.Kept())
	}
}

func TestRetainedCapacityStaysBoundedUnderMixedSizes(t *testing.T) {
	const (
		n        = 100_000
		maxCap   = 4096
		maxItems = 8
	)
	sizes := []int{16, 256, 1024, 1 << 16, 64, 1 << 18, 4096}
	p := NewPool(maxCap, maxItems)
	for i := 0; i < n; i++ {
		sz := sizes[i%len(sizes)]
		b := p.Get(sz)
		b = append(b, byte(i))
		p.Put(b)
	}
	if p.Len() > maxItems {
		t.Errorf("Len = %d, want at most %d", p.Len(), maxItems)
	}
	if p.Retained() > maxCap*maxItems {
		t.Errorf("Retained = %d bytes, want at most %d — the pool is holding every buffer size it has ever seen", p.Retained(), maxCap*maxItems)
	}
	if p.Dropped() == 0 {
		t.Errorf("Dropped = 0, want the oversized buffers to have been refused")
	}
}

func TestPoolStillServesTheCommonSizeAtScale(t *testing.T) {
	const n = 100_000
	p := NewPool(4096, 8)
	for i := 0; i < n; i++ {
		b := p.Get(256)
		if len(b) != 0 || cap(b) < 256 {
			t.Fatalf("Get(256) = len %d cap %d, want len 0 and cap at least 256", len(b), cap(b))
		}
		p.Put(b[:0])
	}
	if p.Retained() > 4096*8 {
		t.Errorf("Retained = %d, want at most %d", p.Retained(), 4096*8)
	}
}
