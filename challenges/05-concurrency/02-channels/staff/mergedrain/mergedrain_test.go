package mergedrain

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

// feed returns a closed-when-drained channel carrying vs.
func feed(vs ...int) <-chan int {
	ch := make(chan int, len(vs))
	for _, v := range vs {
		ch <- v
	}
	close(ch)
	return ch
}

// collect drains ch under a timeout, failing rather than hanging.
func collect(t *testing.T, ch <-chan int) map[int]int {
	t.Helper()
	done := make(chan map[int]int, 1)
	go func() {
		seen := make(map[int]int)
		for v := range ch {
			seen[v]++
		}
		done <- seen
	}()
	select {
	case seen := <-done:
		return seen
	case <-time.After(waitLimit):
		t.Fatal("the merged stream never closed")
		return nil
	}
}

func TestMergeDeliversBothSources(t *testing.T) {
	cases := []struct {
		name               string
		primary, secondary []int
	}{
		{"both_empty", nil, nil},
		{"primary_only", []int{1, 2, 3}, nil},
		{"secondary_only", nil, []int{4, 5}},
		{"both", []int{1, 2}, []int{3, 4, 5}},
		{"lopsided", []int{1}, []int{2, 3, 4, 5, 6, 7, 8}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seen := collect(t, Merge(feed(tc.primary...), feed(tc.secondary...)))

			want := len(tc.primary) + len(tc.secondary)
			total := 0
			for _, n := range seen {
				total += n
			}
			if total != want {
				t.Fatalf("merged %d events, want %d — one source stopped being drained "+
					"when the other closed", total, want)
			}
			for _, v := range append(append([]int(nil), tc.primary...), tc.secondary...) {
				if seen[v] == 0 {
					t.Fatalf("event %d never reached the consumer", v)
				}
			}
		})
	}
}

// TestSecondaryOutlivesPrimary is the discriminator: the primary region closes
// early while the secondary keeps producing for a long time afterwards.
func TestSecondaryOutlivesPrimary(t *testing.T) {
	const tail = 50_000

	primary := feed(1)
	secondary := make(chan int)
	go func() {
		defer close(secondary)
		for i := 0; i < tail; i++ {
			secondary <- i
		}
	}()

	seen := collect(t, Merge(primary, secondary))

	total := 0
	for _, n := range seen {
		total += n
	}
	if want := tail + 1; total != want {
		t.Fatalf("merged %d events, want %d — the merge gave up when the primary "+
			"region closed", total, want)
	}
}

// TestWideMergeLeavesNothingRunning applies the scale pressure over many rounds.
func TestWideMergeLeavesNothingRunning(t *testing.T) {
	const rounds, each = 200, 500

	base := runtime.NumGoroutine()

	for round := 0; round < rounds; round++ {
		a := make([]int, each)
		b := make([]int, each)
		for i := range a {
			a[i] = i
			b[i] = each + i
		}

		seen := collect(t, Merge(feed(a...), feed(b...)))

		total := 0
		for _, n := range seen {
			total += n
		}
		if total != 2*each {
			t.Fatalf("round %d: merged %d events, want %d", round, total, 2*each)
		}
	}

	settle(t, "the merge goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
