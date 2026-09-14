package pipelinebackpressurebug

import (
	"testing"
	"time"
)

func TestRunTransformsInOrder(t *testing.T) {
	s := NewStage(3, 2)
	got := s.Run([]int{1, 2, 3}, func(v int) int { return v * 2 })
	want := []int{2, 4, 6}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Run()[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestShortStreamNeedsNoMoreThanItsLength(t *testing.T) {
	s := NewStage(2, 4)
	if s.BufferCap() != 2 {
		t.Errorf("BufferCap = %d, want 2 — a two-item stream never needs four slots", s.BufferCap())
	}
}

func TestBufferRespectsTheLimit(t *testing.T) {
	s := NewStage(10, 4)
	if s.BufferCap() != 4 {
		t.Errorf("BufferCap = %d, want 4 — the hand-off buffer ignores the configured limit", s.BufferCap())
	}
	if s.Limit() != 4 {
		t.Errorf("Limit = %d, want 4", s.Limit())
	}
}

func TestBufferIsIndependentOfStreamSize(t *testing.T) {
	small := NewStage(1_000, 8)
	big := NewStage(100_000, 8)
	if small.BufferCap() != big.BufferCap() {
		t.Errorf("BufferCap = %d for n=1000 and %d for n=100000 — the buffer scales with the input instead of being bounded",
			small.BufferCap(), big.BufferCap())
	}
	if big.BufferCap() > 8 {
		t.Errorf("BufferCap = %d for n=100000, want at most 8 — the whole stream can sit in memory before the consumer sees any of it", big.BufferCap())
	}
}

func TestRunAtScaleStaysBounded(t *testing.T) {
	const n = 100_000
	in := make([]int, 0, n)
	for i := 0; i < n; i++ {
		in = append(in, i)
	}
	s := NewStage(n, 8)

	done := make(chan []int, 1)
	go func() {
		done <- s.Run(in, func(v int) int { return v + 1 })
	}()

	var out []int
	select {
	case out = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not finish within 2s")
	}

	if len(out) != n {
		t.Fatalf("len(out) = %d, want %d", len(out), n)
	}
	for _, i := range []int{0, 1, n / 2, n - 1} {
		if out[i] != i+1 {
			t.Fatalf("out[%d] = %d, want %d", i, out[i], i+1)
		}
	}
	if s.BufferCap() > s.Limit() {
		t.Errorf("BufferCap = %d, want at most the limit %d", s.BufferCap(), s.Limit())
	}
	if s.Peak() > s.Limit() {
		t.Errorf("peak queue depth = %d, want at most the limit %d — the producer never had to wait for the consumer", s.Peak(), s.Limit())
	}
}

func TestZeroLimitIsTreatedAsOne(t *testing.T) {
	s := NewStage(100, 0)
	if s.Limit() != 1 {
		t.Errorf("Limit = %d, want 1", s.Limit())
	}
	if s.BufferCap() != 1 {
		t.Errorf("BufferCap = %d, want 1", s.BufferCap())
	}
}
