package breakerstate

import (
	"sync"
	"testing"
)

type op string

const (
	opFail    op = "fail"
	opSucceed op = "succeed"
	opProbe   op = "probe"
)

func apply(b *Breaker, ops []op) {
	for _, o := range ops {
		switch o {
		case opFail:
			b.Fail()
		case opSucceed:
			b.Succeed()
		case opProbe:
			b.Probe()
		}
	}
}

func TestBreakerTransitions(t *testing.T) {
	cases := []struct {
		name         string
		threshold    int64
		ops          []op
		wantState    State
		wantFailures int64
		wantTrips    int64
	}{
		{"fresh", 3, nil, Closed, 0, 0},
		{"below_threshold", 3, []op{opFail, opFail}, Closed, 2, 0},
		{"trips_at_threshold", 2, []op{opFail, opFail}, Open, 2, 1},
		{"threshold_clamped", 0, []op{opFail}, Open, 1, 1},
		{"success_clears_failures", 3, []op{opFail, opFail, opSucceed}, Closed, 0, 0},
		{"probe_moves_to_half_open", 1, []op{opFail, opProbe}, HalfOpen, 1, 1},
		{"half_open_failure_reopens", 1, []op{opFail, opProbe, opFail}, Open, 1, 1},
		{"half_open_success_closes", 1, []op{opFail, opProbe, opSucceed}, Closed, 0, 1},
		{"probe_when_closed_is_noop", 2, []op{opProbe}, Closed, 0, 0},
		{"failures_past_open_do_not_retrip", 1, []op{opFail, opFail, opFail}, Open, 3, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBreaker(tc.threshold)
			apply(b, tc.ops)
			if got := b.State(); got != tc.wantState {
				t.Errorf("State() = %d, want %d", got, tc.wantState)
			}
			if got := b.Failures(); got != tc.wantFailures {
				t.Errorf("Failures() = %d, want %d", got, tc.wantFailures)
			}
			if got := b.Trips(); got != tc.wantTrips {
				t.Errorf("Trips() = %d, want %d", got, tc.wantTrips)
			}
		})
	}
}

func TestBreakerReturnValues(t *testing.T) {
	b := NewBreaker(2)
	if got := b.Fail(); got != Closed {
		t.Errorf("first Fail() = %d, want Closed", got)
	}
	if got := b.Fail(); got != Open {
		t.Errorf("second Fail() = %d, want Open", got)
	}
	if !b.Probe() {
		t.Fatal("Probe() on Open = false, want true")
	}
	if got := b.Succeed(); got != Closed {
		t.Errorf("Succeed() in HalfOpen = %d, want Closed", got)
	}
}

// TestBreakerTripsOnce fires a burst of concurrent failures far past the
// threshold. The breaker must open, and the Closed->Open edge must be counted
// exactly once no matter how many goroutines cross the threshold together.
func TestBreakerTripsOnce(t *testing.T) {
	const workers = 64
	b := NewBreaker(8)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			b.Fail()
		}()
	}
	close(start)
	wg.Wait()

	if got := b.State(); got != Open {
		t.Errorf("State() = %d, want Open", got)
	}
	if got := b.Trips(); got != 1 {
		t.Errorf("Trips() = %d, want exactly 1", got)
	}
	if got := b.Failures(); got != workers {
		t.Errorf("Failures() = %d, want %d", got, workers)
	}
}

// TestBreakerSingleProbeWins races many goroutines for the one probe slot.
func TestBreakerSingleProbeWins(t *testing.T) {
	const workers = 32
	b := NewBreaker(1)
	b.Fail()

	start := make(chan struct{})
	won := make([]bool, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			won[i] = b.Probe()
		}(i)
	}
	close(start)
	wg.Wait()

	winners := 0
	for _, w := range won {
		if w {
			winners++
		}
	}
	if winners != 1 {
		t.Errorf("%d goroutines won the probe, want exactly 1", winners)
	}
	if got := b.State(); got != HalfOpen {
		t.Errorf("State() = %d, want HalfOpen", got)
	}
}

// TestBreakerMixedTraffic hammers every transition at once; the breaker must
// stay race-free and always report a legal state.
func TestBreakerMixedTraffic(t *testing.T) {
	const workers = 48
	b := NewBreaker(4)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			switch i % 3 {
			case 0:
				b.Fail()
			case 1:
				b.Succeed()
			default:
				b.Probe()
			}
			if s := b.State(); s != Closed && s != Open && s != HalfOpen {
				t.Errorf("State() = %d, not a legal state", s)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := b.Trips(); got < 0 {
		t.Errorf("Trips() = %d, want >= 0", got)
	}
}
