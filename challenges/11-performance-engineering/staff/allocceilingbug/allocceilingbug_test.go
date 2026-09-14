package allocceilingbug

import (
	"strconv"
	"testing"
)

func fixture(n int) []Entry {
	es := make([]Entry, n)
	for i := range es {
		es[i] = Entry{Name: "s" + strconv.Itoa(i), Value: int64(i % 97)}
	}
	return es
}

func TestHottestPicksLargest(t *testing.T) {
	got, ok := Hottest([]Entry{{"a", 1}, {"b", 3}, {"c", 2}})
	if !ok || got != (Entry{"b", 3}) {
		t.Errorf("Hottest = %v, %v, want {b 3}, true", got, ok)
	}
}

func TestHottestTieGoesToFirstName(t *testing.T) {
	got, _ := Hottest([]Entry{{"zeta", 5}, {"alpha", 5}})
	if got != (Entry{"alpha", 5}) {
		t.Errorf("Hottest = %v, want {alpha 5}", got)
	}
}

func TestHottestEmpty(t *testing.T) {
	if _, ok := Hottest(nil); ok {
		t.Errorf("ok = true, want false")
	}
}

func TestHottestDoesNotReorderInput(t *testing.T) {
	in := []Entry{{"a", 1}, {"b", 3}}
	Hottest(in)
	if in[0] != (Entry{"a", 1}) || in[1] != (Entry{"b", 3}) {
		t.Errorf("input reordered: %v", in)
	}
}

func TestHottestDoesNotAllocate(t *testing.T) {
	es := fixture(4096)
	if got := testing.AllocsPerRun(20, func() { Hottest(es) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — a read-only scan needs no copy of the input", got)
	}
}

func TestHottestHandlesLargeValueGaps(t *testing.T) {
	got, _ := Hottest([]Entry{{"a", -1 << 40}, {"b", 1 << 40}})
	if got.Name != "b" {
		t.Errorf("Hottest = %v, want b", got)
	}
}
