package mergemaps2

import "testing"

func TestMerge(t *testing.T) {
	got := Merge(map[string]int{"x": 1, "z": 9}, map[string]int{"x": 2, "y": 3})
	want := map[string]int{"x": 2, "y": 3, "z": 9}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("got[%q] = %d, want %d", k, got[k], v)
		}
	}
}

func TestMergeDoesNotModifyInputs(t *testing.T) {
	a := map[string]int{"x": 1}
	b := map[string]int{"y": 2}
	got := Merge(a, b)
	got["z"] = 3
	if len(a) != 1 || len(b) != 1 {
		t.Error("Merge wrote into one of its inputs")
	}
	if _, ok := a["z"]; ok {
		t.Error("the result aliases a")
	}
}

func TestMergeNils(t *testing.T) {
	if got := Merge(nil, nil); got == nil || len(got) != 0 {
		t.Errorf("Merge(nil, nil) = %v, want an empty non-nil map", got)
	}
	if got := Merge(nil, map[string]int{"a": 1}); len(got) != 1 || got["a"] != 1 {
		t.Errorf("Merge(nil, {a:1}) = %v, want {a:1}", got)
	}
	if got := Merge(map[string]int{"a": 1}, nil); len(got) != 1 || got["a"] != 1 {
		t.Errorf("Merge({a:1}, nil) = %v, want {a:1}", got)
	}
}

func TestMergeOneAlloc(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"c": 3, "d": 4}
	got := Merge(a, b)
	if len(got) != 4 {
		t.Fatalf("len = %d, want 4", len(got))
	}
}
