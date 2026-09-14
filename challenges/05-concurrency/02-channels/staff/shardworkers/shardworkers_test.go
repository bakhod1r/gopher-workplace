package shardworkers

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func shards(n int) <-chan int {
	ch := make(chan int, n)
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	return ch
}

func index(shard int) int { return shard * 10 }

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

// collect drains out with a bounded wait so a missing close is reported, not
// waited on forever.
func collect(t *testing.T, out <-chan Result) []Result {
	t.Helper()
	var got []Result
	done := make(chan struct{})
	go func() {
		defer close(done)
		for r := range out {
			got = append(got, r)
		}
	}()
	select {
	case <-done:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("out was never closed")
		return nil
	}
}

func TestReindex(t *testing.T) {
	cases := []struct {
		name    string
		nShards int
		workers int
	}{
		{"one_shard_one_worker", 1, 1},
		{"few_shards", 8, 4},
		{"more_workers_than_shards", 3, 16},
		{"workers_clamped", 8, 0},
		{"workers_negative", 8, -4},
		{"no_shards", 0, 4},
		{"many_shards", 2000, 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			got := collect(t, Reindex(shards(tc.nShards), tc.workers, index))

			if len(got) != tc.nShards {
				t.Fatalf("received %d results, want %d", len(got), tc.nShards)
			}
			seen := make(map[int]int, tc.nShards)
			for _, r := range got {
				if r.Docs != index(r.Shard) {
					t.Errorf("shard %d: Docs = %d, want %d", r.Shard, r.Docs, index(r.Shard))
				}
				seen[r.Shard]++
			}
			for i := 0; i < tc.nShards; i++ {
				if seen[i] != 1 {
					t.Errorf("shard %d appeared %d times, want 1", i, seen[i])
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestCloseHappensAfterEveryResult is the contract: the close of out must not
// race the workers still sending into it.
func TestCloseHappensAfterEveryResult(t *testing.T) {
	const nShards, workers = 5000, 8
	base := runtime.NumGoroutine()

	var count atomic.Int64
	out := Reindex(shards(nShards), workers, func(shard int) int {
		// Real indexing work, deterministic and sleep-free.
		acc := 0
		for i := 0; i < 50; i++ {
			acc += i
			runtime.Gosched()
		}
		count.Add(1)
		return shard * 10
	})

	got := collect(t, out)
	if len(got) != nShards {
		t.Fatalf("received %d results, want %d — out was closed before the workers finished", len(got), nShards)
	}
	if got := count.Load(); got != nShards {
		t.Errorf("index ran %d times, want %d", got, nShards)
	}
	waitGoroutines(t, base+2)
}

// TestScaleAndGoroutineCeiling drives 100k shards through a fixed worker pool.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const nShards, workers = 100_000, 8
	base := runtime.NumGoroutine()

	out := Reindex(shards(nShards), workers, index)

	var total, peak, i int
	for r := range out {
		if r.Docs != index(r.Shard) {
			t.Fatalf("shard %d: Docs = %d, want %d", r.Shard, r.Docs, index(r.Shard))
		}
		total++
		if i%4096 == 0 {
			if g := runtime.NumGoroutine(); g > peak {
				peak = g
			}
		}
		i++
	}

	if total != nShards {
		t.Errorf("received %d results, want %d", total, nShards)
	}
	if limit := base + workers + 6; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestNoLeakWhenJobsAreEmpty checks the closer goroutines do not outlive an
// empty run.
func TestNoLeakWhenJobsAreEmpty(t *testing.T) {
	base := runtime.NumGoroutine()
	for i := 0; i < 20; i++ {
		if got := collect(t, Reindex(shards(0), 4, index)); len(got) != 0 {
			t.Fatalf("received %d results from an empty job feed, want 0", len(got))
		}
	}
	waitGoroutines(t, base+2)
}
