package latencyringcapbug

import "testing"

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEmptyRing(t *testing.T) {
	r := NewRing(4)
	if r.Len() != 0 {
		t.Errorf("Len = %d, want 0", r.Len())
	}
	if r.Newest() != 0 {
		t.Errorf("Newest = %d, want 0", r.Newest())
	}
	if len(r.Snapshot()) != 0 {
		t.Errorf("Snapshot = %v, want empty", r.Snapshot())
	}
}

func TestLenSaturatesAtSize(t *testing.T) {
	r := NewRing(3)
	r.PushAll([]int64{1, 2, 3, 4, 5})
	if r.Len() != 3 {
		t.Errorf("Len = %d, want 3", r.Len())
	}
}

func TestSnapshotKeepsNewest(t *testing.T) {
	r := NewRing(3)
	r.PushAll([]int64{1, 2, 3, 4})
	got := r.Snapshot()
	want := []int64{2, 3, 4}
	if !equal(got, want) {
		t.Errorf("Snapshot = %v, want %v — the ring is not overwriting the oldest slot", got, want)
	}
}

func TestNewestIsTheLastPush(t *testing.T) {
	r := NewRing(4)
	r.PushAll([]int64{10, 20, 30})
	if r.Newest() != 30 {
		t.Errorf("Newest = %d, want 30 — the sample was not written into the ring's own storage", r.Newest())
	}
}

func TestCapacityIsFixedAtScale(t *testing.T) {
	const (
		size = 128
		n    = 100_000
	)
	r := NewRing(size)
	for i := int64(0); i < n; i++ {
		r.Push(i)
	}
	if len(r.buf) != size {
		t.Errorf("len(buf) = %d, want %d — the ring grew instead of overwriting", len(r.buf), size)
	}
	if r.Cap() != size {
		t.Errorf("Cap = %d, want %d — the ring allocated new storage as it ran", r.Cap(), size)
	}
	if r.Len() != size {
		t.Errorf("Len = %d, want %d", r.Len(), size)
	}
}

func TestWindowAtScaleIsTheNewestSamples(t *testing.T) {
	const (
		size = 128
		n    = 100_000
	)
	r := NewRing(size)
	for i := int64(0); i < n; i++ {
		r.Push(i * 2)
	}
	got := r.Snapshot()
	want := make([]int64, 0, size)
	for i := int64(n - size); i < n; i++ {
		want = append(want, i*2)
	}
	if !equal(got, want) {
		t.Errorf("Snapshot() first/last = %d/%d, want %d/%d — the retained window is not the newest %d samples",
			got[0], got[len(got)-1], want[0], want[len(want)-1], size)
	}
	if r.Newest() != (n-1)*2 {
		t.Errorf("Newest = %d, want %d", r.Newest(), (n-1)*2)
	}
}
