package tickcollapse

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

func TestCollapseDeliversWhenTheConsumerKeepsUp(t *testing.T) {
	cases := []struct{ readings int }{{0}, {1}, {5}}

	for _, tc := range cases {
		src := make(chan int)
		out := make(chan int)

		go Collapse(src, out)
		go func() {
			defer close(src)
			for i := 0; i < tc.readings; i++ {
				src <- i
			}
		}()

		got := make([]int, 0, tc.readings)
		done := make(chan struct{})
		go func() {
			defer close(done)
			for v := range out {
				got = append(got, v)
			}
		}()

		select {
		case <-done:
		case <-time.After(waitLimit):
			t.Fatalf("readings=%d: out was never closed", tc.readings)
		}

		if tc.readings == 0 {
			if len(got) != 0 {
				t.Fatalf("readings=0: got %v, want nothing", got)
			}
			continue
		}
		if len(got) == 0 {
			t.Fatalf("readings=%d: the consumer saw nothing", tc.readings)
		}
		if last := got[len(got)-1]; last != tc.readings-1 {
			t.Fatalf("readings=%d: last reading = %d, want %d — the newest reading must "+
				"always be delivered", tc.readings, last, tc.readings-1)
		}
		for i := 1; i < len(got); i++ {
			if got[i] <= got[i-1] {
				t.Fatalf("readings=%d: got %v, want strictly increasing", tc.readings, got)
			}
		}
	}
}

// TestSlowConsumerNeverHoldsUpTheProducer is the discriminator: the producer is
// four orders of magnitude faster than the consumer. It must run to completion
// unimpeded, and the consumer must see recent readings rather than a backlog.
func TestSlowConsumerNeverHoldsUpTheProducer(t *testing.T) {
	const readings = 200_000

	base := runtime.NumGoroutine()

	src := make(chan int)
	out := make(chan int)

	go Collapse(src, out)

	produced := make(chan struct{})
	go func() {
		defer close(produced)
		defer close(src)
		for i := 0; i < readings; i++ {
			src <- i
		}
	}()

	var got []int
	consumed := make(chan struct{})
	go func() {
		defer close(consumed)
		for v := range out {
			got = append(got, v)
			time.Sleep(time.Millisecond)
		}
	}()

	select {
	case <-produced:
	case <-time.After(waitLimit):
		t.Fatal("the producer was still blocked — a superseded reading was queued " +
			"instead of dropped")
	}

	select {
	case <-consumed:
	case <-time.After(waitLimit):
		t.Fatal("out was never closed")
	}

	if len(got) == 0 {
		t.Fatal("the consumer saw no readings at all")
	}
	if len(got) > readings/10 {
		t.Fatalf("the consumer saw %d of %d readings — superseded readings were kept "+
			"instead of collapsed", len(got), readings)
	}
	for i := 1; i < len(got); i++ {
		if got[i] <= got[i-1] {
			t.Fatalf("reading %d = %d follows %d — readings must only move forward",
				i, got[i], got[i-1])
		}
	}
	if last := got[len(got)-1]; last != readings-1 {
		t.Fatalf("last reading = %d, want %d — the final level must be delivered",
			last, readings-1)
	}

	settle(t, "the collapse goroutine to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
