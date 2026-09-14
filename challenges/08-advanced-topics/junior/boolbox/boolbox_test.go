package boolbox

import "testing"

func TestBoolPtr(t *testing.T) {
	p := BoolPtr(true)
	if p == nil {
		t.Fatal("BoolPtr = nil")
	}
	if *p != true {
		t.Errorf("*p = %v, want true", *p)
	}
	if q := BoolPtr(false); *q != false {
		t.Errorf("*q = %v, want false", *q)
	}
}

func TestBoolPtrDistinct(t *testing.T) {
	a, b := BoolPtr(true), BoolPtr(true)
	if a == b {
		t.Fatal("two calls returned the same pointer; each must get its own variable")
	}
	*a = false
	if *b != true {
		t.Error("writing through one pointer changed the other")
	}
}

func TestBoolPtrIndependentOfCaller(t *testing.T) {
	v := true
	p := BoolPtr(v)
	v = false
	if *p != true {
		t.Error("the result tracked the caller's variable; it must hold a copy")
	}
}
