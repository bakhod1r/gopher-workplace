package atomicpaddingbug

import (
	"sync"
	"testing"
	"unsafe"
)

func TestCountersComeFirst(t *testing.T) {
	var s Stats
	if got := unsafe.Offsetof(s.hits); got != 0 {
		t.Errorf("hits is at offset %d, want 0 — the 64-bit counters must lead the struct, where 64-bit alignment is guaranteed on every architecture", got)
	}
	if got := unsafe.Offsetof(s.misses); got%8 != 0 {
		t.Errorf("misses is at offset %d, want a multiple of 8", got)
	}
}

func TestCountersCount(t *testing.T) {
	var s Stats
	s.Hit()
	s.Hit()
	s.Miss()
	if s.Hits() != 2 || s.Misses() != 1 {
		t.Errorf("Hits = %d, Misses = %d, want 2 and 1", s.Hits(), s.Misses())
	}
}

func TestEnabledFlagStillWorks(t *testing.T) {
	var s Stats
	if s.Enabled() {
		t.Errorf("Enabled = true, want false")
	}
	s.Enable()
	if !s.Enabled() {
		t.Errorf("Enabled = false, want true")
	}
}

func TestCountersUnderConcurrency(t *testing.T) {
	var s Stats
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				s.Hit()
			}
		}()
	}
	wg.Wait()
	if s.Hits() != 8000 {
		t.Errorf("Hits = %d, want 8000", s.Hits())
	}
}
