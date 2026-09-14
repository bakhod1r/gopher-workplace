package unsafeslice

import (
	"testing"
	"unsafe"
)

func TestViewLengthAndCapacity(t *testing.T) {
	a := [4]int64{1, 2, 3, 4}
	v := View(&a, 2)
	if len(v) != 2 {
		t.Errorf("len = %d, want 2", len(v))
	}
	if cap(v) != 2 {
		t.Errorf("cap = %d, want 2: unsafe.Slice sets cap to the length asked for", cap(v))
	}
	if v[0] != 1 || v[1] != 2 {
		t.Errorf("View = %v, want [1 2]", v)
	}
}

func TestViewSharesTheArray(t *testing.T) {
	a := [4]int64{1, 2, 3, 4}
	v := View(&a, 4)
	if unsafe.SliceData(v) != &a[0] {
		t.Error("the view must start at &a[0], not at a copy")
	}
	v[3] = 99
	if a[3] != 99 {
		t.Errorf("a[3] = %d, want 99: a write through the view must reach the array", a[3])
	}
	a[0] = -1
	if v[0] != -1 {
		t.Errorf("v[0] = %d, want -1: a write to the array must be visible in the view", v[0])
	}
}

func TestViewOfTheWholeArray(t *testing.T) {
	a := [4]int64{5, 6, 7, 8}
	v := View(&a, 4)
	want := []int64{5, 6, 7, 8}
	for i := range want {
		if v[i] != want[i] {
			t.Errorf("v[%d] = %d, want %d", i, v[i], want[i])
		}
	}
}

func TestViewOfOneElement(t *testing.T) {
	a := [4]int64{7, 0, 0, 0}
	v := View(&a, 1)
	if len(v) != 1 || v[0] != 7 {
		t.Errorf("View(&a, 1) = %v, want [7]", v)
	}
}

func TestViewRejectsBadInput(t *testing.T) {
	a := [4]int64{1, 2, 3, 4}
	if got := View(nil, 2); got != nil {
		t.Errorf("View(nil, 2) = %v, want nil", got)
	}
	if got := View(&a, 0); got != nil {
		t.Errorf("View(&a, 0) = %v, want nil", got)
	}
	if got := View(&a, -1); got != nil {
		t.Errorf("View(&a, -1) = %v, want nil", got)
	}
	if got := View(&a, 5); got != nil {
		t.Errorf("View(&a, 5) = %v, want nil: the view may not leave the array", got)
	}
}
