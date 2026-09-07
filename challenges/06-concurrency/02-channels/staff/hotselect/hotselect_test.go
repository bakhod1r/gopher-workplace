package hotselect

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

func feed(vs ...int) <-chan int {
	ch := make(chan int, len(vs))
	for _, v := range vs {
		ch <- v
	}
	close(ch)
	return ch
}

func TestFollowAppliesEveryEvent(t *testing.T) {
	cases := []struct {
		name   string
		events []int
		want   int
	}{
		{"empty", nil, 0},
		{"one", []int{7}, 1},
		{"many", []int{1, 2, 3, 4, 5}, 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var f Follower
			never := make(chan struct{})

			if got := f.Follow(feed(tc.events...), never); got != tc.want {
				t.Fatalf("Follow() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestFollowStopsOnCancel(t *testing.T) {
	var f Follower
	in := make(chan int)
	cancel := make(chan struct{})

	done := make(chan int, 1)
	go func() { done <- f.Follow(in, cancel) }()

	in <- 1
	in <- 2
	close(cancel)

	select {
	case got := <-done:
		if got != 2 {
			t.Fatalf("Follow() = %d, want 2", got)
		}
	case <-time.After(waitLimit):
		t.Fatal("Follow did not return after cancel")
	}
}

// TestIdleFollowerStaysParked is the discriminator and the resource ceiling: a
// quiet stream delivers a handful of events over a real interval, and the
// follower must sleep through the gaps rather than spin on them.
func TestIdleFollowerStaysParked(t *testing.T) {
	const events = 5

	base := runtime.NumGoroutine()

	var f Follower
	in := make(chan int)
	cancel := make(chan struct{})

	go func() {
		defer close(in)
		for i := 0; i < events; i++ {
			time.Sleep(20 * time.Millisecond)
			in <- i
		}
	}()

	done := make(chan int, 1)
	go func() { done <- f.Follow(in, cancel) }()

	select {
	case got := <-done:
		if got != events {
			t.Fatalf("Follow() = %d, want %d", got, events)
		}
	case <-time.After(waitLimit):
		t.Fatal("Follow did not return when the stream closed")
	}

	// A parked follower wakes once per event plus the final close. Anything in
	// the thousands means it burned the idle time on a core the write path needs.
	if loops := f.Loops(); loops > 4*events+16 {
		t.Fatalf("the follower went round its loop %d times for %d events over 100ms of "+
			"idle time — it spun instead of parking", loops, events)
	}

	settle(t, "the follower to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
