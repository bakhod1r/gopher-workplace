package reportcollect

import (
	"runtime"
	"sort"
	"testing"
	"time"
)

func shards(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func build(shard int) Report { return Report{Shard: shard, Rows: shard * 3} }

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d: the shard goroutines are blocked on a send nobody receives", runtime.NumGoroutine(), limit)
}

// collectWithin runs Collect and fails if it does not return in time, rather
// than deadlocking the test binary.
func collectWithin(t *testing.T, shards []int, f func(int) Report) []Report {
	t.Helper()
	done := make(chan []Report, 1)
	go func() { done <- Collect(shards, f) }()
	select {
	case got := <-done:
		return got
	case <-time.After(10 * time.Second):
		t.Fatalf("Collect did not return for %d shards — it is waiting for goroutines that are waiting for it", len(shards))
		return nil
	}
}

func TestCollect(t *testing.T) {
	cases := []struct {
		name string
		n    int
	}{
		{"single_shard", 1},
		{"two_shards", 2},
		{"eight_shards", 8},
		{"no_shards", 0},
		{"many_shards", 500},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			got := collectWithin(t, shards(tc.n), build)

			if len(got) != tc.n {
				t.Fatalf("collected %d reports, want %d", len(got), tc.n)
			}
			sort.Slice(got, func(i, j int) bool { return got[i].Shard < got[j].Shard })
			for i, r := range got {
				if r.Shard != i {
					t.Errorf("report %d is for shard %d, want %d", i, r.Shard, i)
				}
				if want := build(r.Shard).Rows; r.Rows != want {
					t.Errorf("shard %d: Rows = %d, want %d", r.Shard, r.Rows, want)
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestCollectDoesNotDeadlock is the point of the exercise: with an unbuffered
// result channel, the collector has to be receiving while the producers send.
func TestCollectDoesNotDeadlock(t *testing.T) {
	for _, n := range []int{1, 2, 64, 1000} {
		base := runtime.NumGoroutine()
		got := collectWithin(t, shards(n), build)
		if len(got) != n {
			t.Fatalf("collected %d reports for %d shards, want %d", len(got), n, n)
		}
		waitGoroutines(t, base+2)
	}
}

// TestEveryShardIsBuiltExactlyOnce checks no report is dropped or duplicated.
func TestEveryShardIsBuiltExactlyOnce(t *testing.T) {
	const n = 2000
	base := runtime.NumGoroutine()

	got := collectWithin(t, shards(n), build)
	if len(got) != n {
		t.Fatalf("collected %d reports, want %d", len(got), n)
	}
	seen := make(map[int]int, n)
	for _, r := range got {
		seen[r.Shard]++
	}
	for i := 0; i < n; i++ {
		if seen[i] != 1 {
			t.Errorf("shard %d appears %d times, want 1", i, seen[i])
		}
	}
	waitGoroutines(t, base+2)
}

// TestRepeatedCollectsDoNotLeak is the resource ceiling: five hundred rollups
// must leave the goroutine count where it started.
func TestRepeatedCollectsDoNotLeak(t *testing.T) {
	const rounds, n = 500, 16
	base := runtime.NumGoroutine()

	for i := 0; i < rounds; i++ {
		got := collectWithin(t, shards(n), build)
		if len(got) != n {
			t.Fatalf("round %d: collected %d reports, want %d", i, len(got), n)
		}
		limit := base + 8
		deadline := time.Now().Add(2 * time.Second)
		for runtime.NumGoroutine() > limit && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		if runtime.NumGoroutine() > limit {
			t.Fatalf("round %d: %d goroutines still live, want <= %d", i, runtime.NumGoroutine(), limit)
		}
	}
	waitGoroutines(t, base+2)
}

// TestWideFanOut runs the rollup at fleet scale, where buffering one report per
// shard is exactly what the unbuffered channel exists to avoid.
func TestWideFanOut(t *testing.T) {
	const n = 20_000
	base := runtime.NumGoroutine()

	got := collectWithin(t, shards(n), build)
	if len(got) != n {
		t.Fatalf("collected %d reports, want %d", len(got), n)
	}
	waitGoroutines(t, base+2)
}
