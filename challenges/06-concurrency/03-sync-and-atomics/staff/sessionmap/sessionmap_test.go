package sessionmap

import (
	"runtime"
	"strconv"
	"sync"
	"testing"
)

func TestTouch(t *testing.T) {
	cases := []struct {
		name  string
		touch []string
		id    string
		want  int64
	}{
		{"single_touch", []string{"s1"}, "s1", 1},
		{"repeated_touches", []string{"s1", "s1", "s1"}, "s1", 3},
		{"other_session", []string{"s1", "s2"}, "s2", 1},
		{"untouched_session", []string{"s1"}, "s9", 0},
		{"empty_store", nil, "s1", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewStore()
			for _, id := range tc.touch {
				s.Touch(id)
			}
			if got := s.Hits(tc.id); got != tc.want {
				t.Errorf("Hits(%q) = %d, want %d", tc.id, got, tc.want)
			}
		})
	}
}

func TestTotal(t *testing.T) {
	s := NewStore()
	for _, id := range []string{"a", "b", "a"} {
		s.Touch(id)
	}
	if got := s.Total(); got != 3 {
		t.Errorf("Total() = %d, want 3", got)
	}
}

// TestConcurrentTouchesAreNotLost is the pressure test: 100_000 requests
// across every core, spread over a handful of hot sessions, while the reaper
// walks the store. Every touch must be counted and the run must be race-free.
func TestConcurrentTouchesAreNotLost(t *testing.T) {
	const (
		touches  = 100_000
		sessions = 8
	)

	workers := runtime.GOMAXPROCS(0)
	if workers < 2 {
		workers = 2
	}
	perWorker := touches / workers

	s := NewStore()
	start := make(chan struct{})
	stop := make(chan struct{})

	var writers, reaper sync.WaitGroup

	reaper.Add(1)
	go func() {
		defer reaper.Done()
		<-start
		for {
			select {
			case <-stop:
				return
			default:
			}
			_ = s.Total()
		}
	}()

	writers.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer writers.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				s.Touch("session-" + strconv.Itoa((w+i)%sessions))
			}
		}(w)
	}

	close(start)
	writers.Wait()
	close(stop)
	reaper.Wait()

	want := int64(workers * perWorker)
	if got := s.Total(); got != want {
		t.Fatalf("Total() = %d, want %d — %d touches were lost", got, want, want-got)
	}
}
