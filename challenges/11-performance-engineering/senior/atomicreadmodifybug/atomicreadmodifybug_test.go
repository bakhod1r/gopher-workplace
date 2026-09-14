package atomicreadmodifybug

import (
	"sync"
	"testing"
)

func TestNextStartsAtOne(t *testing.T) {
	var s Sequence
	if got := s.Next(); got != 1 {
		t.Errorf("Next = %d, want 1 — the value returned is the id just claimed", got)
	}
}

func TestNextIncrements(t *testing.T) {
	var s Sequence
	s.Next()
	if got := s.Next(); got != 2 {
		t.Errorf("Next = %d, want 2", got)
	}
}

func TestNextMatchesClaimed(t *testing.T) {
	var s Sequence
	var last int64
	for i := 0; i < 5; i++ {
		last = s.Next()
	}
	if last != s.Claimed() {
		t.Errorf("last id %d, Claimed %d — they must agree", last, s.Claimed())
	}
}

func TestNextNeverRepeats(t *testing.T) {
	var s Sequence
	var mu sync.Mutex
	seen := make(map[int64]bool)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				id := s.Next()
				mu.Lock()
				if seen[id] {
					t.Errorf("id %d handed out twice", id)
				}
				seen[id] = true
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(seen) != 800 {
		t.Errorf("distinct ids = %d, want 800", len(seen))
	}
}
