package samepointee

import "testing"

func TestSame(t *testing.T) {
	x, y := 1, 1
	if !Same(&x, &x) {
		t.Error("Same(&x, &x) = false, want true")
	}
	if Same(&x, &y) {
		t.Error("Same(&x, &y) = true, want false: equal values, different variables")
	}
}

func TestSameNil(t *testing.T) {
	if !Same(nil, nil) {
		t.Error("Same(nil, nil) = false, want true")
	}
	x := 0
	if Same(&x, nil) || Same(nil, &x) {
		t.Error("a nil pointer is not the same as a real one")
	}
}

func TestSameArrayElements(t *testing.T) {
	a := [2]int{}
	if Same(&a[0], &a[1]) {
		t.Error("distinct elements are distinct variables")
	}
	p := &a[0]
	if !Same(p, &a[0]) {
		t.Error("the same element taken twice is the same variable")
	}
}

func TestSameNoAlloc(t *testing.T) {
	x, y := 1, 2
	if n := testing.AllocsPerRun(100, func() { Same(&x, &y) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
