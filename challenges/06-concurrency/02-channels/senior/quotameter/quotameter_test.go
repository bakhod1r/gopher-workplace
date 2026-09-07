package quotameter

import (
	"testing"
	"time"
)

func usageStream(units ...int) <-chan int {
	ch := make(chan int, len(units))
	for _, u := range units {
		ch <- u
	}
	close(ch)
	return ch
}

func TestMeterUsage(t *testing.T) {
	cases := []struct {
		name  string
		units []int
		want  int
	}{
		{"three_bursts", []int{1, 2, 3}, 6},
		{"single_unit", []int{5}, 5},
		{"empty_stream", nil, 0},
		{"zero_units", []int{0, 0}, 0},
		{"large_stream", []int{10, 20, 30, 40}, 100},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MeterUsage(usageStream(tc.units...), make(chan struct{})); got != tc.want {
				t.Errorf("MeterUsage = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestQuietGapDoesNotEndTheMeter hands the meter an open, momentarily empty
// stream. A meter that gives up on a quiet moment stops receiving, and the
// send below can never complete.
func TestQuietGapDoesNotEndTheMeter(t *testing.T) {
	usage := make(chan int)
	done := make(chan struct{})
	total := make(chan int, 1)

	go func() { total <- MeterUsage(usage, done) }()

	for _, units := range []int{3, 4} {
		select {
		case usage <- units:
		case <-time.After(3 * time.Second):
			t.Fatal("the meter stopped receiving during a quiet gap: it returned early")
		}
	}
	close(usage)

	select {
	case got := <-total:
		if got != 7 {
			t.Errorf("MeterUsage = %d, want 7", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("MeterUsage never returned")
	}
}

func TestEndOfBillingPeriodStopsTheMeter(t *testing.T) {
	usage := make(chan int)
	done := make(chan struct{})
	total := make(chan int, 1)

	go func() { total <- MeterUsage(usage, done) }()

	select {
	case usage <- 9:
	case <-time.After(3 * time.Second):
		t.Fatal("the meter was not receiving")
	}
	close(done)

	select {
	case got := <-total:
		if got != 9 {
			t.Errorf("MeterUsage = %d, want 9", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("MeterUsage did not stop when the billing period ended")
	}
}
