package peaktracker

import (
	"runtime"
	"sync"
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

func TestObserveKeepsTheHighest(t *testing.T) {
	cases := []struct {
		name    string
		samples []int64
		want    int64
	}{
		{"empty", nil, 0},
		{"rising", []int64{1, 2, 3}, 3},
		{"falling", []int64{3, 2, 1}, 3},
		{"mixed", []int64{2, 7, 4, 7, 1}, 7},
		{"single", []int64{5}, 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var p Peak
			for _, v := range tc.samples {
				p.Observe(v)
			}
			if got := p.Max(); got != tc.want {
				t.Fatalf("Max() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestConcurrentObservationsKeepThePeak is the discriminator: a brief spike is
// observed by one goroutine while the others report the ordinary traffic around
// it, over enough rounds that a lost update is a certainty.
func TestConcurrentObservationsKeepThePeak(t *testing.T) {
	const rounds, observers, spike = 500, 32, int64(1_000_000)

	base := runtime.NumGoroutine()

	for round := 0; round < rounds; round++ {
		var p Peak

		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < observers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				for j := 0; j < 200; j++ {
					p.Observe(int64(j))
				}
			}()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			p.Observe(spike)
		}()

		close(start)
		wg.Wait()

		if got := p.Max(); got != spike {
			t.Fatalf("round %d: Max() = %d, want %d — the spike was overwritten by an "+
				"ordinary reading, and the capacity plan under-provisions the fleet",
				round, got, spike)
		}
	}

	settle(t, "the observers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestPeakNeverGoesDown is the invariant, checked while the samples arrive.
func TestPeakNeverGoesDown(t *testing.T) {
	const observers, each = 32, 5_000

	var p Peak

	stop := make(chan struct{})
	var readWG sync.WaitGroup
	readWG.Add(1)
	go func() {
		defer readWG.Done()
		var last int64
		for {
			select {
			case <-stop:
				return
			default:
			}
			got := p.Max()
			if got < last {
				t.Errorf("Max() fell from %d to %d", last, got)
				return
			}
			last = got
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < observers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				p.Observe(int64(j % 977))
			}
		}()
	}
	wg.Wait()
	close(stop)
	readWG.Wait()

	if got := p.Max(); got != 976 {
		t.Fatalf("Max() = %d, want 976", got)
	}
}
