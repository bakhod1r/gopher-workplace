package zerofill

import "testing"

func TestResetZeroesElementsInPlace(t *testing.T) {
	s := []int{1, 2, 3}
	sLen, sCap, _ := Reset(s, nil)
	if sLen != 3 || sCap != 3 {
		t.Errorf("got len %d cap %d, want 3 and 3 — clearing must not change the shape", sLen, sCap)
	}
	for i, v := range s {
		if v != 0 {
			t.Errorf("s[%d] = %d, want 0 — the caller's slice must be zeroed", i, v)
		}
	}
}

func TestResetKeepsCapacity(t *testing.T) {
	s := make([]int, 2, 8)
	s[0], s[1] = 4, 5
	sLen, sCap, _ := Reset(s, nil)
	if sLen != 2 || sCap != 8 {
		t.Errorf("got len %d cap %d, want 2 and 8", sLen, sCap)
	}
}

func TestResetEmptiesTheMapTheCallerHolds(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	_, _, mLen := Reset(nil, m)
	if mLen != 0 {
		t.Errorf("map length = %d, want 0", mLen)
	}
	if len(m) != 0 {
		t.Errorf("the caller's map still holds %d entries", len(m))
	}
	if v, ok := m["a"]; ok || v != 0 {
		t.Errorf("m[\"a\"] = (%d, %t), want (0, false)", v, ok)
	}
}

func TestResetMapStaysUsable(t *testing.T) {
	m := map[string]int{"a": 1}
	Reset(nil, m)
	m["c"] = 3
	if m["c"] != 3 {
		t.Errorf("the map is not usable after Reset")
	}
}

func TestResetNilInputs(t *testing.T) {
	sLen, sCap, mLen := Reset(nil, nil)
	if sLen != 0 || sCap != 0 || mLen != 0 {
		t.Errorf("got (%d, %d, %d), want zeros", sLen, sCap, mLen)
	}
}

func TestResetEmptySliceAndMap(t *testing.T) {
	sLen, sCap, mLen := Reset([]int{}, map[string]int{})
	if sLen != 0 || sCap != 0 || mLen != 0 {
		t.Errorf("got (%d, %d, %d), want zeros", sLen, sCap, mLen)
	}
}
