package pipelinebackpressurebug

import (
	"reflect"
	"sync"
	"testing"
	"time"
)

type tracker struct {
	mu       sync.Mutex
	inFlight int
	peak     int
}

func (t *tracker) enter() {
	t.mu.Lock()
	t.inFlight++
	if t.inFlight > t.peak {
		t.peak = t.inFlight
	}
	t.mu.Unlock()
}

func (t *tracker) leave() {
	t.mu.Lock()
	t.inFlight--
	t.mu.Unlock()
}

func (t *tracker) Peak() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.peak
}

func TestRunTransformsInOrder(t *testing.T) {
	s := NewStage(2, func(v int) int { return v * 2 })
	got := s.Run([]int{1, 2, 3})
	if !reflect.DeepEqual(got, []int{2, 4, 6}) {
		t.Errorf("Run = %v, want [2 4 6]", got)
	}
}

func TestRunRespectsTheLimit(t *testing.T) {
	const limit = 3
	var tr tracker
	s := NewStage(limit, func(v int) int {
		tr.enter()
		defer tr.leave()
		time.Sleep(20 * time.Millisecond)
		return v
	})
	items := make([]int, 60)
	for i := range items {
		items[i] = i
	}
	s.Run(items)
	if got := tr.Peak(); got > limit {
		t.Errorf("peak in flight = %d, want at most %d — the stage must apply backpressure", got, limit)
	}
}

func TestRunLimitOne(t *testing.T) {
	var tr tracker
	s := NewStage(1, func(v int) int {
		tr.enter()
		defer tr.leave()
		return v + 1
	})
	got := s.Run([]int{1, 2, 3, 4})
	if !reflect.DeepEqual(got, []int{2, 3, 4, 5}) {
		t.Errorf("Run = %v, want [2 3 4 5]", got)
	}
	if tr.Peak() > 1 {
		t.Errorf("peak in flight = %d, want 1", tr.Peak())
	}
}

func TestRunEmpty(t *testing.T) {
	s := NewStage(4, func(v int) int { return v })
	got := s.Run(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Run = %v, want empty non-nil slice", got)
	}
}

func TestRunUsesConcurrency(t *testing.T) {
	const limit = 4
	var tr tracker
	var mu sync.Mutex
	started := 0
	release := make(chan struct{})
	s := NewStage(limit, func(v int) int {
		tr.enter()
		defer tr.leave()
		mu.Lock()
		started++
		reached := started == limit
		mu.Unlock()
		if reached {
			close(release)
		}
		<-release
		return v
	})
	s.Run([]int{1, 2, 3, 4})
	if tr.Peak() != limit {
		t.Errorf("peak in flight = %d, want %d — the limit is a ceiling, not a serialisation", tr.Peak(), limit)
	}
}
