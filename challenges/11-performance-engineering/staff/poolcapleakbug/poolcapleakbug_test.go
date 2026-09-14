package poolcapleakbug

import "testing"

func payloads(n, size int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		out[i] = make([]byte, size)
	}
	return out
}

func TestResetEmptiesTheBatch(t *testing.T) {
	b := &Batch{}
	for _, p := range payloads(3, 8) {
		b.Add(p)
	}
	b.Reset()
	if b.Len() != 0 {
		t.Errorf("Len = %d, want 0", b.Len())
	}
}

func TestResetReleasesPayloads(t *testing.T) {
	b := &Batch{}
	for _, p := range payloads(4, 8) {
		b.Add(p)
	}
	b.Reset()
	if got := b.Retained(); got != 0 {
		t.Errorf("Retained = %d, want 0 — a reset batch must not pin the payloads it held", got)
	}
}

func TestResetKeepsRowStorage(t *testing.T) {
	b := &Batch{}
	for _, p := range payloads(8, 8) {
		b.Add(p)
	}
	before := cap(b.rows)
	b.Reset()
	if cap(b.rows) != before {
		t.Errorf("cap = %d, want %d — the row storage must be reused", cap(b.rows), before)
	}
}

func TestPooledBatchComesBackClean(t *testing.T) {
	p := NewPool()
	b := p.Get()
	for _, pl := range payloads(5, 8) {
		b.Add(pl)
	}
	p.Put(b)
	again := p.Get()
	if again.Len() != 0 || again.Retained() != 0 {
		t.Errorf("Len = %d, Retained = %d, want 0 and 0", again.Len(), again.Retained())
	}
}

func TestBatchStillUsableAfterReset(t *testing.T) {
	b := &Batch{}
	b.Add([]byte("x"))
	b.Reset()
	b.Add([]byte("y"))
	if b.Len() != 1 || string(b.rows[0]) != "y" {
		t.Errorf("batch unusable after Reset: %q", b.rows)
	}
}
