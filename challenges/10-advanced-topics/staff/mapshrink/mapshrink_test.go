package mapshrink

import (
	"strconv"
	"testing"
)

func fill(s *Store, n int) {
	for i := 0; i < n; i++ {
		s.Set(strconv.Itoa(i), i)
	}
}

func TestStoreKeepsEntries(t *testing.T) {
	s := NewStore(4)
	fill(s, 10)
	if s.Len() != 10 {
		t.Fatalf("Len = %d, want 10", s.Len())
	}
	if v, ok := s.Get("3"); !ok || v != 3 {
		t.Errorf("Get(3) = %d, %t, want 3, true", v, ok)
	}
}

func TestDeleteRebuildsPastTheThreshold(t *testing.T) {
	s := NewStore(4)
	fill(s, 1000)
	for i := 0; i < 900; i++ {
		s.Delete(strconv.Itoa(i))
	}
	if s.Rebuilds() == 0 {
		t.Fatal("the map was never rebuilt — its bucket memory still tracks the peak")
	}
	if s.Peak() > 4*s.Len() {
		t.Errorf("Peak = %d for %d live entries, want the sizing to follow the live set", s.Peak(), s.Len())
	}
}

func TestRebuildKeepsTheData(t *testing.T) {
	s := NewStore(4)
	fill(s, 1000)
	for i := 0; i < 900; i++ {
		s.Delete(strconv.Itoa(i))
	}
	if s.Len() != 100 {
		t.Fatalf("Len = %d, want 100", s.Len())
	}
	for i := 900; i < 1000; i++ {
		if v, ok := s.Get(strconv.Itoa(i)); !ok || v != i {
			t.Fatalf("Get(%d) = %d, %t, want %d, true", i, v, ok, i)
		}
	}
	if _, ok := s.Get("0"); ok {
		t.Error("a deleted key survived the rebuild")
	}
}

func TestNoRebuildWhileTheMapIsBusy(t *testing.T) {
	s := NewStore(4)
	fill(s, 100)
	for i := 0; i < 10; i++ {
		s.Delete(strconv.Itoa(i))
	}
	if s.Rebuilds() != 0 {
		t.Errorf("Rebuilds = %d, want 0 — rebuilding on every delete is worse than not shrinking", s.Rebuilds())
	}
}

func TestDeleteMissingKey(t *testing.T) {
	s := NewStore(4)
	fill(s, 4)
	s.Delete("nope")
	if s.Len() != 4 || s.Rebuilds() != 0 {
		t.Errorf("Len = %d, Rebuilds = %d, want 4 and 0", s.Len(), s.Rebuilds())
	}
}

// TestBurstThenIdleStaysBounded is the dial: after a large burst is deleted,
// the map's sizing must follow the live set, and the number of rebuilds must
// stay logarithmic in the burst rather than linear.
func TestBurstThenIdleStaysBounded(t *testing.T) {
	s := NewStore(4)
	const n = 200000
	fill(s, n)
	for i := 0; i < n-10; i++ {
		s.Delete(strconv.Itoa(i))
	}
	if s.Len() != 10 {
		t.Fatalf("Len = %d, want 10", s.Len())
	}
	if s.Peak() > 40 {
		t.Errorf("Peak = %d for 10 live entries, want the bucket memory to follow the live set", s.Peak())
	}
	if s.Rebuilds() > 20 {
		t.Errorf("Rebuilds = %d, want at most 20 for %d deletes", s.Rebuilds(), n)
	}
}
