package growexact

import (
	"testing"
	"unsafe"
)

func TestGrow(t *testing.T) {
	a := make([]int, 2, 2)
	a[0], a[1] = 1, 2
	got := Grow(a, 6)
	if len(got) != 2 || cap(got) != 8 {
		t.Fatalf("len, cap = %d, %d, want 2, 8", len(got), cap(got))
	}
	if got[0] != 1 || got[1] != 2 {
		t.Errorf("got = %v, want [1 2]: elements must be copied", got)
	}
}

func TestGrowKeepsSliceWithRoom(t *testing.T) {
	a := make([]int, 2, 16)
	got := Grow(a, 4)
	if unsafe.SliceData(got) != unsafe.SliceData(a) {
		t.Error("reallocated despite spare capacity")
	}
	if cap(got) != 16 {
		t.Errorf("cap = %d, want 16: capacity must not shrink", cap(got))
	}
}

func TestGrowEdges(t *testing.T) {
	if got := Grow(nil, 0); len(got) != 0 {
		t.Errorf("Grow(nil, 0) = %v, want empty", got)
	}
	got := Grow(nil, 3)
	if len(got) != 0 || cap(got) != 3 {
		t.Errorf("len, cap = %d, %d, want 0, 3", len(got), cap(got))
	}
	a := make([]int, 1, 4)
	if got := Grow(a, -5); cap(got) != 4 {
		t.Errorf("cap = %d, want 4: a negative n must not shrink anything", cap(got))
	}
}

func TestGrowAppendsWithoutRealloc(t *testing.T) {
	got := Grow(make([]int, 0, 0), 4)
	before := unsafe.SliceData(got[:1])
	for i := 0; i < 4; i++ {
		got = append(got, i)
	}
	if unsafe.SliceData(got) != before {
		t.Error("appending n elements reallocated; the capacity was not enough")
	}
}
