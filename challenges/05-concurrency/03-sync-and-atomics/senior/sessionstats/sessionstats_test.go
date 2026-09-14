package sessionstats

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestRecord(t *testing.T) {
	cases := []struct {
		name    string
		records [][2]string // {session, event}
		session string
		want    int
	}{
		{"single_event", [][2]string{{"s1", "click"}}, "s1", 1},
		{"repeated_events", [][2]string{{"s1", "a"}, {"s1", "b"}, {"s1", "c"}}, "s1", 3},
		{"two_sessions", [][2]string{{"s1", "a"}, {"s2", "b"}}, "s2", 1},
		{"unknown_session", [][2]string{{"s1", "a"}}, "s9", 0},
		{"empty_stats", nil, "s1", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewStats()
			for _, r := range tc.records {
				s.Record(r[0], r[1])
			}
			if got := s.Count(tc.session); got != tc.want {
				t.Fatalf("Count(%q) = %d, want %d", tc.session, got, tc.want)
			}
		})
	}
}

func TestSessions(t *testing.T) {
	s := NewStats()
	for _, id := range []string{"z", "a", "z", "m"} {
		s.Record(id, "evt")
	}
	want := []string{"a", "m", "z"}
	if got := s.Sessions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Sessions() = %v, want %v", got, want)
	}
}

// TestConcurrentRecordsAreNotLost is the regression test: the analytics
// pipeline records events for the same sessions from many goroutines, and
// every event must survive.
func TestConcurrentRecordsAreNotLost(t *testing.T) {
	const (
		workers  = 32
		perWork  = 256
		sessions = 4
	)
	s := NewStats()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWork; i++ {
				s.Record(fmt.Sprintf("sess-%d", i%sessions), fmt.Sprintf("evt-%d-%d", w, i))
			}
		}(w)
	}
	close(start)
	wg.Wait()

	wantTotal := workers * perWork
	if got := s.Total(); got != wantTotal {
		t.Fatalf("Total() = %d, want %d — %d events were lost", got, wantTotal, wantTotal-got)
	}
	for i := 0; i < sessions; i++ {
		id := fmt.Sprintf("sess-%d", i)
		want := workers * perWork / sessions
		if got := s.Count(id); got != want {
			t.Errorf("Count(%q) = %d, want %d", id, got, want)
		}
	}
}
