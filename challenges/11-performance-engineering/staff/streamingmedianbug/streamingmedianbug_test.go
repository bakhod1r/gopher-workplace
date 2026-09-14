package streamingmedianbug

import (
	"testing"
	"time"
)

func TestMedianOfOneSample(t *testing.T) {
	s := New()
	s.Push(4)
	got, ok := s.Median()
	if !ok || got != 4 {
		t.Errorf("Median = %v, %v, want 4, true", got, ok)
	}
}

func TestMedianOfEmptyStream(t *testing.T) {
	if _, ok := New().Median(); ok {
		t.Error("Median on an empty stream reported a value")
	}
}

func TestHalvesKeepTheBalanceInvariant(t *testing.T) {
	s := New()
	for i := 1; i <= 20; i++ {
		s.Push(float64(i % 7))
		lo, hi := s.Halves()
		wantLo := (i + 1) / 2
		if lo != wantLo || lo+hi != i {
			t.Fatalf("after %d pushes Halves = %d, %d, want %d, %d — low must hold ceil(n/2)", i, lo, hi, wantLo, i-wantLo)
		}
	}
}

func TestMedianTracksAGrowingStream(t *testing.T) {
	s := New()
	values := []float64{5, 15, 1, 3, 8, 7, 9, 2, 6, 4}
	wants := []float64{5, 10, 5, 4, 5, 6, 7, 6, 6, 5.5}
	for i, v := range values {
		s.Push(v)
		got, ok := s.Median()
		if !ok || got != wants[i] {
			t.Fatalf("after %d samples Median = %v, want %v", i+1, got, wants[i])
		}
	}
}

func TestMedianHandlesRepeatedValues(t *testing.T) {
	s := New()
	for i := 0; i < 7; i++ {
		s.Push(3)
	}
	if got, _ := s.Median(); got != 3 {
		t.Errorf("Median = %v, want 3", got)
	}
}

func TestMedianDoesNotAllocate(t *testing.T) {
	s := New()
	for i := 0; i < 1000; i++ {
		s.Push(float64(i % 37))
	}
	if got := testing.AllocsPerRun(100, func() { s.Median() }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — the median is read from the heap tops, not recomputed", got)
	}
}

func TestStreamScales(t *testing.T) {
	const n = 400000
	done := make(chan float64, 1)
	go func() {
		s := New()
		var last float64
		for i := 0; i < n; i++ {
			s.Push(float64((i * 7919) % 1000))
			last, _ = s.Median()
		}
		done <- last
	}()
	select {
	case got := <-done:
		if got < 400 || got > 600 {
			t.Errorf("final median = %v, want the middle of a uniform 0..999 stream", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%d pushes with a median query each did not finish in 3s — push must stay O(log n)", n)
	}
}
