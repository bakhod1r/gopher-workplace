package cachestalebug

import "testing"

func TestTotalAfterUpdate(t *testing.T) {
	s := NewStore()
	s.Set("a", 1)
	if got := s.Total(); got != 1 {
		t.Fatalf("Total = %d, want 1", got)
	}
	s.Set("a", 5)
	if got := s.Total(); got != 5 {
		t.Errorf("Total = %d, want 5 — the cached total must not survive a write", got)
	}
}

func TestTotalAfterInsert(t *testing.T) {
	s := NewStore()
	s.Set("a", 2)
	s.Total()
	s.Set("b", 3)
	if got := s.Total(); got != 5 {
		t.Errorf("Total = %d, want 5", got)
	}
}

func TestTotalAfterDelete(t *testing.T) {
	s := NewStore()
	s.Set("a", 2)
	s.Set("b", 3)
	s.Total()
	s.Delete("b")
	if got := s.Total(); got != 2 {
		t.Errorf("Total = %d, want 2", got)
	}
}

func TestTotalRepeatedReadsAgree(t *testing.T) {
	s := NewStore()
	s.Set("a", 4)
	first := s.Total()
	if second := s.Total(); second != first {
		t.Errorf("Total = %d then %d, want the same", first, second)
	}
}

func TestTotalEmpty(t *testing.T) {
	if got := NewStore().Total(); got != 0 {
		t.Errorf("Total = %d, want 0", got)
	}
}
