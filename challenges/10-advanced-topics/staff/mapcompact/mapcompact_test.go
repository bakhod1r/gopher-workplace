package mapcompact

import (
	"strconv"
	"testing"
)

func TestCompactKeepsEntries(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	got := Compact(m)
	if len(got) != 2 || got["a"] != 1 || got["b"] != 2 {
		t.Errorf("Compact = %v, want {a:1 b:2}", got)
	}
}

func TestCompactRebuildsSmallMaps(t *testing.T) {
	m := make(map[string]int, 100000)
	for i := 0; i < 100000; i++ {
		m[strconv.Itoa(i)] = i
	}
	for i := 0; i < 100000; i++ {
		delete(m, strconv.Itoa(i))
	}
	m["kept"] = 7
	got := Compact(m)
	got["probe"] = 1
	if _, ok := m["probe"]; ok {
		t.Error("Compact returned the same map; a mostly-empty map must be rebuilt")
	}
	if got["kept"] != 7 {
		t.Errorf("got[kept] = %d, want 7", got["kept"])
	}
}

func TestCompactKeepsLargeMaps(t *testing.T) {
	m := make(map[string]int, threshold*2)
	for i := 0; i < threshold+10; i++ {
		m[strconv.Itoa(i)] = i
	}
	got := Compact(m)
	got["probe"] = 1
	if _, ok := m["probe"]; !ok {
		t.Error("a large map was rebuilt; that copy is not worth paying for")
	}
}

func TestCompactNil(t *testing.T) {
	got := Compact(nil)
	if got == nil {
		t.Fatal("Compact(nil) = nil, want an empty non-nil map")
	}
	got["a"] = 1
	if len(got) != 1 {
		t.Error("the returned map is not usable")
	}
}
