package dropoldest

import (
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

// drain reads everything the sink still holds, under a timeout.
func drain(t *testing.T, s *Sink) []int {
	t.Helper()
	s.Close()
	done := make(chan []int, 1)
	go func() {
		var all []int
		for v := range s.Samples() {
			all = append(all, v)
		}
		done <- all
	}()
	select {
	case all := <-done:
		return all
	case <-time.After(waitLimit):
		t.Fatal("the sink never closed")
		return nil
	}
}

func TestSinkKeepsTheNewestSamples(t *testing.T) {
	cases := []struct {
		name     string
		capacity int
		offered  int
		want     []int
	}{
		{"under_capacity", 4, 3, []int{0, 1, 2}},
		{"exactly_full", 3, 3, []int{0, 1, 2}},
		{"one_over", 3, 4, []int{1, 2, 3}},
		{"far_over", 2, 10, []int{8, 9}},
		{"capacity_one", 1, 5, []int{4}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSink(tc.capacity)
			for i := 0; i < tc.offered; i++ {
				s.Offer(i)
			}

			got := drain(t, s)

			if len(got) != len(tc.want) {
				t.Fatalf("sink holds %v, want %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("sink holds %v, want %v — the dashboard would be showing "+
						"the oldest samples instead of the current state", got, tc.want)
				}
			}
		})
	}
}

// TestOfferNeverBlocksUnderFlood is the pressure test: a collector far faster
// than any exporter must never be blocked, and the sink must never exceed its
// bound — while still ending up holding the most recent samples.
func TestOfferNeverBlocksUnderFlood(t *testing.T) {
	const capacity, samples = 128, 500_000

	base := runtime.NumGoroutine()

	s := NewSink(capacity)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < samples; i++ {
			s.Offer(i)
		}
	}()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Offer blocked the collector — the sink must drop, not wait")
	}

	got := drain(t, s)

	if len(got) != capacity {
		t.Fatalf("sink holds %d samples, want %d", len(got), capacity)
	}
	for i, v := range got {
		if want := samples - capacity + i; v != want {
			t.Fatalf("sample %d = %d, want %d — the sink kept the oldest samples and "+
				"threw away everything recent", i, v, want)
		}
	}

	settle(t, "the collector to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
