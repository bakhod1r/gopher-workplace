package traceflush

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

// drain consumes the stream the way the collector does — with `for range` — and
// fails if the channel is never closed instead of hanging on it.
func drain(t *testing.T, ch <-chan Span) map[int]int {
	t.Helper()
	type result struct{ perShard map[int]int }
	done := make(chan result, 1)
	go func() {
		seen := make(map[int]int)
		for span := range ch {
			seen[span.Shard]++
		}
		done <- result{seen}
	}()
	select {
	case r := <-done:
		return r.perShard
	case <-time.After(waitLimit):
		t.Fatalf("the stream was never closed — the collector would wait forever holding " +
			"the export buffer")
		return nil
	}
}

func TestFlushEmitsEveryShardAndCloses(t *testing.T) {
	cases := []struct{ shards, perShard int }{
		{0, 10},
		{1, 0},
		{1, 5},
		{4, 10},
		{16, 3},
	}

	for _, tc := range cases {
		seen := drain(t, Flush(tc.shards, tc.perShard))

		if len(seen) > tc.shards {
			t.Fatalf("shards=%d: saw spans from %d shards", tc.shards, len(seen))
		}
		for shard := 0; shard < tc.shards; shard++ {
			if got := seen[shard]; got != tc.perShard {
				t.Fatalf("shards=%d: shard %d emitted %d spans, want %d",
					tc.shards, shard, got, tc.perShard)
			}
		}
	}
}

// TestWideFlushClosesExactlyOnce is the pressure test: 500 shards of 1_000
// spans must all arrive, the stream must close once the last shard is done, and
// nothing may be left running afterwards.
func TestWideFlushClosesExactlyOnce(t *testing.T) {
	const shards, perShard = 500, 1_000

	base := runtime.NumGoroutine()

	seen := drain(t, Flush(shards, perShard))

	total := 0
	for shard := 0; shard < shards; shard++ {
		if got := seen[shard]; got != perShard {
			t.Fatalf("shard %d emitted %d spans, want %d — the stream closed before the "+
				"last flusher had finished", shard, got, perShard)
		}
		total += seen[shard]
	}
	if want := shards * perShard; total != want {
		t.Fatalf("collected %d spans, want %d", total, want)
	}

	settle(t, "the flushers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
