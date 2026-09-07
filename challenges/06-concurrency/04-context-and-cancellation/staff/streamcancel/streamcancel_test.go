package streamcancel

import (
	"context"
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

func rows(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestPublishStreamsEveryRow(t *testing.T) {
	for _, n := range []int{0, 1, 500} {
		out := make(chan int, n)

		done := make(chan int, 1)
		go func() { done <- Publish(context.Background(), rows(n), out) }()

		select {
		case got := <-done:
			if got != n {
				t.Fatalf("n=%d: published %d rows, want %d", n, got, n)
			}
		case <-time.After(waitLimit):
			t.Fatalf("n=%d: Publish never returned", n)
		}

		if len(out) != n {
			t.Fatalf("n=%d: subscriber received %d rows, want %d", n, len(out), n)
		}
	}
}

// TestSubscriberDisconnectStopsTheStream is the discriminator: the browser goes
// away after ten rows of a very large result set.
func TestSubscriberDisconnectStopsTheStream(t *testing.T) {
	const total = 5_000_000

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	out := make(chan int)

	done := make(chan int, 1)
	go func() { done <- Publish(ctx, rows(total), out) }()

	for i := 0; i < 10; i++ {
		<-out
	}
	cancel()

	select {
	case got := <-done:
		if got >= total {
			t.Fatalf("published %d of %d rows after the subscriber disconnected", got, total)
		}
	case <-time.After(waitLimit):
		t.Fatal("the publisher is still streaming to a subscriber that has gone — the " +
			"database cursor stays open for the whole scan")
	}

	settle(t, "the publisher to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestDeadlineStopsTheStream covers the deadline form.
func TestDeadlineStopsTheStream(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	out := make(chan int)
	done := make(chan int, 1)
	go func() { done <- Publish(ctx, rows(1_000_000), out) }()

	<-out

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the stream outlived its deadline")
	}
}

// TestManyDisconnectsLeakNothing applies the pressure: subscribers come and go
// constantly, and no publisher may be left parked on a send.
func TestManyDisconnectsLeakNothing(t *testing.T) {
	const streams = 500

	base := runtime.NumGoroutine()

	for i := 0; i < streams; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		out := make(chan int)

		done := make(chan int, 1)
		go func() { done <- Publish(ctx, rows(100_000), out) }()

		<-out
		cancel()

		select {
		case <-done:
		case <-time.After(waitLimit):
			t.Fatalf("stream %d never stopped", i)
		}
	}

	settle(t, "the publishers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
