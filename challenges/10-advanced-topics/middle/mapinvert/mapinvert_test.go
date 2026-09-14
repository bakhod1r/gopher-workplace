package mapinvert

import "testing"

func TestInvert(t *testing.T) {
	got := Invert(map[string]int{"a": 1, "b": 2})
	if len(got) != 2 || got[1] != "a" || got[2] != "b" {
		t.Errorf("Invert = %v, want map[1:a 2:b]", got)
	}
}

func TestInvertEmpty(t *testing.T) {
	got := Invert(nil)
	if got == nil {
		t.Fatal("Invert(nil) = nil, want an empty map")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestInvertDuplicateValues(t *testing.T) {
	got := Invert(map[string]int{"a": 1, "b": 1})
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1: duplicate values collapse", len(got))
	}
	if got[1] != "a" && got[1] != "b" {
		t.Errorf("got[1] = %q, want one of the original keys", got[1])
	}
}

func TestInvertIsIndependent(t *testing.T) {
	m := map[string]int{"a": 1}
	got := Invert(m)
	m["a"] = 2
	if got[1] != "a" {
		t.Error("the result tracked a later change to m")
	}
}
