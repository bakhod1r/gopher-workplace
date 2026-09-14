package heartbeatclock

import (
	"sync"
	"testing"
)

func TestCounters(t *testing.T) {
	cases := []struct {
		name        string
		beats       int
		misses      int
		wantBeats   int64
		wantMissed  int64
		wantHealthy bool
	}{
		{"fresh", 0, 0, 0, 0, false},
		{"one_beat", 1, 0, 1, 0, true},
		{"beats_and_misses", 5, 2, 5, 2, true},
		{"all_missed", 3, 3, 3, 3, false},
		{"more_missed_than_beats", 1, 4, 1, 4, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMonitor()
			for i := 0; i < tc.beats; i++ {
				m.Beat()
			}
			for i := 0; i < tc.misses; i++ {
				m.Miss()
			}
			if got := m.Beats(); got != tc.wantBeats {
				t.Errorf("Beats() = %d, want %d", got, tc.wantBeats)
			}
			if got := m.Missed(); got != tc.wantMissed {
				t.Errorf("Missed() = %d, want %d", got, tc.wantMissed)
			}
			if got := m.Healthy(); got != tc.wantHealthy {
				t.Errorf("Healthy() = %v, want %v", got, tc.wantHealthy)
			}
		})
	}
}

// TestHealthEndpointReadsWhileFleetBeats is the regression test: the health
// endpoint polls the counters while the workers are still writing them.
func TestHealthEndpointReadsWhileFleetBeats(t *testing.T) {
	const (
		workers  = 16
		beats    = 500
		pollers  = 4
		pollLoop = 500
	)
	m := NewMonitor()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers + pollers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < beats; j++ {
				m.Beat()
			}
		}()
	}
	for i := 0; i < pollers; i++ {
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < pollLoop; j++ {
				if got := m.Beats(); got < 0 {
					t.Errorf("Beats() = %d, want >= 0", got)
					return
				}
				m.Healthy()
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := m.Beats(); got != workers*beats {
		t.Errorf("Beats() = %d, want %d", got, workers*beats)
	}
}
