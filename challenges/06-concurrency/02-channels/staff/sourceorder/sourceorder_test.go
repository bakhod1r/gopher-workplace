package sourceorder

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

// shard returns a stream of n records for one source, in transaction order.
func shard(source, n int) <-chan Record {
	ch := make(chan Record)
	go func() {
		defer close(ch)
		for seq := 0; seq < n; seq++ {
			ch <- Record{Source: source, Seq: seq}
		}
	}()
	return ch
}

// replay drains the merged stream, checking each source's order as it goes.
func replay(t *testing.T, ch <-chan Record, sources int) []int {
	t.Helper()
	type result struct{ counts []int }
	done := make(chan result, 1)
	go func() {
		counts := make([]int, sources)
		for r := range ch {
			if r.Seq != counts[r.Source] {
				done <- result{nil}
				//nolint:staticcheck // the receiver reports the failure
				for range ch {
				}
				return
			}
			counts[r.Source]++
		}
		done <- result{counts}
	}()
	select {
	case res := <-done:
		if res.counts == nil {
			t.Fatal("a shard's records arrived out of transaction order — the replica " +
				"would apply an update before the row it depends on")
		}
		return res.counts
	case <-time.After(waitLimit):
		t.Fatal("the merged stream never closed")
		return nil
	}
}

func TestMergePreservesPerSourceOrder(t *testing.T) {
	cases := []struct {
		name    string
		sources int
		perSrc  int
	}{
		{"no_sources", 0, 0},
		{"one_source", 1, 5},
		{"two_sources", 2, 50},
		{"many_sources", 8, 20},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srcs := make([]<-chan Record, tc.sources)
			for i := range srcs {
				srcs[i] = shard(i, tc.perSrc)
			}

			counts := replay(t, Merge(srcs...), tc.sources)

			for i, got := range counts {
				if got != tc.perSrc {
					t.Fatalf("source %d replayed %d records, want %d", i, got, tc.perSrc)
				}
			}
		})
	}
}

// TestWideReplayKeepsShardOrder is the pressure test: 16 shards of 10_000
// records each, where any reordering inside a shard is a corrupted replica.
func TestWideReplayKeepsShardOrder(t *testing.T) {
	const sources, perSrc = 16, 10_000

	base := runtime.NumGoroutine()

	srcs := make([]<-chan Record, sources)
	for i := range srcs {
		srcs[i] = shard(i, perSrc)
	}

	counts := replay(t, Merge(srcs...), sources)

	for i, got := range counts {
		if got != perSrc {
			t.Fatalf("source %d replayed %d records, want %d", i, got, perSrc)
		}
	}

	settle(t, "the merge goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
