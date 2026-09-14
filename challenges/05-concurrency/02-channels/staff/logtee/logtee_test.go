package logtee

import (
	"fmt"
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

func feed(lines ...string) <-chan string {
	ch := make(chan string, len(lines))
	for _, l := range lines {
		ch <- l
	}
	close(ch)
	return ch
}

// drainBoth consumes both outputs concurrently and fails if either never closes.
func drainBoth(t *testing.T, local, remote <-chan string, slowRemote time.Duration) (got1, got2 []string) {
	t.Helper()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for l := range local {
			got1 = append(got1, l)
		}
	}()
	go func() {
		defer wg.Done()
		for l := range remote {
			got2 = append(got2, l)
			if slowRemote > 0 {
				time.Sleep(slowRemote)
			}
		}
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("one of the outputs never closed — its writer never flushes and the log " +
			"file is left open")
	}
	return got1, got2
}

func TestBothConsumersSeeEveryLine(t *testing.T) {
	lines := []string{"a", "b", "c"}

	local, remote := Tee(feed(lines...))
	got1, got2 := drainBoth(t, local, remote, 0)

	for _, got := range [][]string{got1, got2} {
		if len(got) != len(lines) {
			t.Fatalf("a consumer saw %v, want %v", got, lines)
		}
		for i := range lines {
			if got[i] != lines[i] {
				t.Fatalf("a consumer saw %v, want %v — lines must stay in order", got, lines)
			}
		}
	}
}

// TestBothStreamsClose is the discriminator: the source ends, and both writers
// have to be told so they can flush.
func TestBothStreamsClose(t *testing.T) {
	base := runtime.NumGoroutine()

	local, remote := Tee(feed("a"))
	got1, got2 := drainBoth(t, local, remote, 0)

	if len(got1) != 1 || len(got2) != 1 {
		t.Fatalf("consumers saw %v and %v, want one line each", got1, got2)
	}

	settle(t, "the tee to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestEmptySourceClosesBoth is the sharpest form: nothing is ever sent, so the
// close is the only thing either consumer can observe.
func TestEmptySourceClosesBoth(t *testing.T) {
	local, remote := Tee(feed())
	got1, got2 := drainBoth(t, local, remote, 0)

	if len(got1) != 0 || len(got2) != 0 {
		t.Fatalf("consumers saw %v and %v, want nothing", got1, got2)
	}
}

// TestSlowConsumerStillGetsEveryLine keeps the tee honest under uneven speeds.
func TestSlowConsumerStillGetsEveryLine(t *testing.T) {
	const lines = 200

	base := runtime.NumGoroutine()

	all := make([]string, lines)
	for i := range all {
		all[i] = fmt.Sprintf("line-%d", i)
	}

	local, remote := Tee(feed(all...))
	got1, got2 := drainBoth(t, local, remote, 100*time.Microsecond)

	for _, got := range [][]string{got1, got2} {
		if len(got) != lines {
			t.Fatalf("a consumer saw %d lines, want %d", len(got), lines)
		}
		for i := range all {
			if got[i] != all[i] {
				t.Fatalf("line %d was %q, want %q", i, got[i], all[i])
			}
		}
	}

	settle(t, "the tee to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
