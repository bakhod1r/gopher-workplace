package dedupewindow

import (
	"fmt"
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

func feed(ids ...string) <-chan string {
	ch := make(chan string, len(ids))
	for _, id := range ids {
		ch <- id
	}
	close(ch)
	return ch
}

// collect drains the stage under a hard bound.
func collect(t *testing.T, ch <-chan string) []string {
	t.Helper()
	done := make(chan []string, 1)
	go func() {
		var got []string
		for v := range ch {
			got = append(got, v)
		}
		done <- got
	}()
	select {
	case got := <-done:
		return got
	case <-time.After(waitLimit):
		t.Fatal("the stage never closed its output")
		return nil
	}
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestDedupeSuppressesRepeats(t *testing.T) {
	cases := []struct {
		name   string
		window int
		in     []string
		want   []string
	}{
		{"empty", 3, nil, nil},
		{"no_repeats", 3, []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{"adjacent", 3, []string{"a", "a", "b"}, []string{"a", "b"}},
		{"interleaved", 3, []string{"a", "b", "a", "c", "a"}, []string{"a", "b", "c"}},
		{"outside_window", 2, []string{"a", "b", "c", "a"}, []string{"a", "b", "c", "a"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := collect(t, Dedupe(feed(tc.in...), tc.window))

			if !equal(got, tc.want) {
				t.Fatalf("Dedupe(%v, window=%d) = %v, want %v — a retry that arrived a "+
					"few messages behind its original was forwarded again",
					tc.in, tc.window, got, tc.want)
			}
		})
	}
}

// TestRetriesInterleavedWithTraffic is the discriminator: the broker's retries
// arrive behind whatever else was in flight, never back to back.
func TestRetriesInterleavedWithTraffic(t *testing.T) {
	const window = 8

	var in []string
	var want []string
	for i := 0; i < 200; i++ {
		id := fmt.Sprintf("m%d", i)
		in = append(in, id)
		want = append(want, id)
		if i%3 == 0 && i >= 3 {
			// A retry of the id from three messages ago.
			in = append(in, fmt.Sprintf("m%d", i-3))
		}
	}

	got := collect(t, Dedupe(feed(in...), window))

	if !equal(got, want) {
		t.Fatalf("the stage forwarded %d ids, want %d — retries that arrived a few "+
			"messages behind their original were not suppressed", len(got), len(want))
	}
}

// TestWindowIsBounded keeps the memory finite: an id older than the window is
// forgotten and forwarded again.
func TestWindowIsBounded(t *testing.T) {
	const window = 4

	in := []string{"a", "b", "c", "d", "e", "a"}
	want := []string{"a", "b", "c", "d", "e", "a"}

	got := collect(t, Dedupe(feed(in...), window))

	if !equal(got, want) {
		t.Fatalf("Dedupe(%v, window=%d) = %v, want %v — the window must forget ids that "+
			"have fallen out of it", in, window, got, want)
	}
}

// TestLongStreamLeavesNothingRunning applies the pressure.
func TestLongStreamLeavesNothingRunning(t *testing.T) {
	const ids, window = 100_000, 64

	base := runtime.NumGoroutine()

	in := make([]string, 0, ids*2)
	for i := 0; i < ids; i++ {
		id := fmt.Sprintf("m%d", i)
		in = append(in, id, id)
	}

	got := collect(t, Dedupe(feed(in...), window))

	if len(got) != ids {
		t.Fatalf("the stage forwarded %d ids, want %d", len(got), ids)
	}

	settle(t, "the stage to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
