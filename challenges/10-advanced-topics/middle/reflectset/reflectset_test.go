package reflectset

import "testing"

type target struct {
	N      int
	Name   string
	hidden int
}

func TestSetInt(t *testing.T) {
	var s target
	if !SetInt(&s, "N", 5) {
		t.Fatal("SetInt = false, want true")
	}
	if s.N != 5 {
		t.Errorf("s.N = %d, want 5", s.N)
	}
}

func TestSetIntRejects(t *testing.T) {
	var s target
	cases := []struct {
		v     any
		field string
		why   string
	}{
		{&s, "Missing", "no such field"},
		{&s, "Name", "wrong kind"},
		{&s, "hidden", "unexported"},
		{s, "N", "not a pointer"},
		{(*target)(nil), "N", "nil pointer"},
		{nil, "N", "nil any"},
	}
	for _, tc := range cases {
		if SetInt(tc.v, tc.field, 1) {
			t.Errorf("SetInt(%s) = true, want false", tc.why)
		}
	}
	if s.hidden != 0 || s.Name != "" {
		t.Error("a rejected call still mutated the struct")
	}
}

func TestSetIntPointerToNonStruct(t *testing.T) {
	n := 0
	if SetInt(&n, "N", 5) {
		t.Error("SetInt on *int = true, want false")
	}
}
