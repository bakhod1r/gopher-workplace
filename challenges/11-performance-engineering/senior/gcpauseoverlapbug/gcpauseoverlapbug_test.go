package gcpauseoverlapbug

import (
	"reflect"
	"testing"
)

func TestPausedCountsOverlapOnce(t *testing.T) {
	if got := PausedMicros([]Span{{0, 10}, {5, 15}}); got != 15 {
		t.Errorf("PausedMicros = %v, want 15 — overlapping spans are the same pause", got)
	}
}

func TestPausedIdenticalSpans(t *testing.T) {
	if got := PausedMicros([]Span{{0, 10}, {0, 10}, {0, 10}}); got != 10 {
		t.Errorf("PausedMicros = %v, want 10", got)
	}
}

func TestPausedContainedSpan(t *testing.T) {
	if got := PausedMicros([]Span{{0, 100}, {10, 20}}); got != 100 {
		t.Errorf("PausedMicros = %v, want 100 — a span inside another adds nothing", got)
	}
}

func TestPausedDisjointSpans(t *testing.T) {
	if got := PausedMicros([]Span{{0, 10}, {20, 25}}); got != 15 {
		t.Errorf("PausedMicros = %v, want 15", got)
	}
}

func TestPausedIgnoresEmptySpans(t *testing.T) {
	if got := PausedMicros([]Span{{5, 5}, {10, 3}, {0, 4}}); got != 4 {
		t.Errorf("PausedMicros = %v, want 4", got)
	}
}

func TestPausedDoesNotReorderInput(t *testing.T) {
	in := []Span{{20, 25}, {0, 10}}
	PausedMicros(in)
	if !reflect.DeepEqual(in, []Span{{20, 25}, {0, 10}}) {
		t.Errorf("input reordered: %v", in)
	}
}

func TestPausedEmpty(t *testing.T) {
	if got := PausedMicros(nil); got != 0 {
		t.Errorf("PausedMicros = %v, want 0", got)
	}
}
