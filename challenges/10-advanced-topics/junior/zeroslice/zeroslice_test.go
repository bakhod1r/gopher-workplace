package zeroslice

import (
	"testing"
	"unsafe"
)

func TestZero(t *testing.T) {
	b := []int{1, 2, 3}
	got := Zero(b)
	for i, v := range got {
		if v != 0 {
			t.Errorf("got[%d] = %d, want 0", i, v)
		}
	}
	if len(got) != 3 {
		t.Errorf("len = %d, want 3: length must not change", len(got))
	}
}

func TestZeroKeepsBackingArray(t *testing.T) {
	b := make([]int, 3, 8)
	got := Zero(b)
	if unsafe.SliceData(got) != unsafe.SliceData(b) {
		t.Error("a new array was allocated; reuse the caller's")
	}
	if cap(got) != 8 {
		t.Errorf("cap = %d, want 8", cap(got))
	}
}

func TestZeroEmpty(t *testing.T) {
	if got := Zero(nil); len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestZeroNoAlloc(t *testing.T) {
	b := make([]int, 64)
	if n := testing.AllocsPerRun(100, func() { Zero(b) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
