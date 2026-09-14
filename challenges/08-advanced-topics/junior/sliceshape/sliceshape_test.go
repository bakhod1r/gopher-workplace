package sliceshape

import "testing"

func TestShape(t *testing.T) {
	l, c := Shape(make([]int, 2, 8))
	if l != 2 || c != 8 {
		t.Errorf("Shape = %d, %d, want 2, 8", l, c)
	}
}

func TestShapeNil(t *testing.T) {
	if l, c := Shape(nil); l != 0 || c != 0 {
		t.Errorf("Shape(nil) = %d, %d, want 0, 0", l, c)
	}
}

func TestShapeReslice(t *testing.T) {
	a := make([]int, 8, 8)
	if l, c := Shape(a[:2]); l != 2 || c != 8 {
		t.Errorf("Shape(a[:2]) = %d, %d, want 2, 8: capacity runs to the end of the array", l, c)
	}
	if l, c := Shape(a[6:]); l != 2 || c != 2 {
		t.Errorf("Shape(a[6:]) = %d, %d, want 2, 2: capacity is measured from the new start", l, c)
	}
	if l, c := Shape(a[2:4:6]); l != 2 || c != 4 {
		t.Errorf("Shape(a[2:4:6]) = %d, %d, want 2, 4: the third index caps it", l, c)
	}
}

func TestShapeNoAlloc(t *testing.T) {
	a := make([]int, 4, 16)
	if n := testing.AllocsPerRun(200, func() { Shape(a) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
