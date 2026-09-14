package sessionregistry

import (
	"fmt"
	"sync"
	"testing"
)

func TestRegistry(t *testing.T) {
	cases := []struct {
		name    string
		touches []string
		session string
		want    int
	}{
		{"never_seen", nil, "s1", 0},
		{"seen_once", []string{"s1"}, "s1", 1},
		{"seen_twice", []string{"s1", "s1"}, "s1", 2},
		{"other_session", []string{"s2", "s2"}, "s1", 0},
		{"interleaved", []string{"s1", "s2", "s1"}, "s1", 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRegistry()
			for _, s := range tc.touches {
				r.Touch(s)
			}
			if got := r.Count(tc.session); got != tc.want {
				t.Fatalf("Count(%q) = %d, want %d", tc.session, got, tc.want)
			}
		})
	}
}

// TestRegistryUnderLoad is the graded constraint: the whole edge fleet touches
// the registry at once and every sighting must be counted. A read lock permits
// many holders at the same time, so mutating under it is mutating unguarded.
func TestRegistryUnderLoad(t *testing.T) {
	const (
		workers   = 32
		perWorker = 4_096
		sessions  = 16
	)

	r := NewRegistry()
	var wg sync.WaitGroup
	start := make(chan struct{})

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				r.Touch(fmt.Sprintf("session-%d", i%sessions))
			}
		}(w)
	}
	close(start)
	wg.Wait()

	want := workers * perWorker / sessions
	total := 0
	for i := 0; i < sessions; i++ {
		session := fmt.Sprintf("session-%d", i)
		got := r.Count(session)
		total += got
		if got != want {
			t.Errorf("Count(%q) = %d, want %d — %d sightings were lost", session, got, want, want-got)
		}
	}
	if total != workers*perWorker {
		t.Fatalf("registry holds %d sightings, want %d", total, workers*perWorker)
	}
}
