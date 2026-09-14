package regionmerge

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func feed(region string, n int, buf int) <-chan Reading {
	ch := make(chan Reading, buf)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- Reading{Region: region, Value: int64(i)}
		}
	}()
	return ch
}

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

// collect drains out, failing the test if the merge does not finish in time.
func collect(t *testing.T, out <-chan Reading) map[string]int {
	t.Helper()
	counts := make(map[string]int)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for r := range out {
			counts[r.Region]++
		}
	}()
	select {
	case <-done:
		return counts
	case <-time.After(10 * time.Second):
		t.Fatal("merge did not finish: out was never closed")
		return nil
	}
}

func TestMergeRegions(t *testing.T) {
	cases := []struct {
		name         string
		nPrimary     int
		nStandby     int
		bufPrimary   int
		bufStandby   int
		wantP, wantS int
	}{
		{"both_feeds", 4, 4, 0, 0, 4, 4},
		{"primary_only", 5, 0, 0, 0, 5, 0},
		{"standby_only", 0, 5, 0, 0, 0, 5},
		{"neither", 0, 0, 0, 0, 0, 0},
		{"uneven_buffered", 32, 3, 8, 2, 32, 3},
		{"standby_heavy", 2, 64, 0, 16, 2, 64},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			p := feed("primary", tc.nPrimary, tc.bufPrimary)
			s := feed("standby", tc.nStandby, tc.bufStandby)
			out := make(chan Reading, 4)

			go MergeRegions(p, s, out)
			counts := collect(t, out)

			if counts["primary"] != tc.wantP {
				t.Errorf("primary readings = %d, want %d", counts["primary"], tc.wantP)
			}
			if counts["standby"] != tc.wantS {
				t.Errorf("standby readings = %d, want %d", counts["standby"], tc.wantS)
			}
			if extra := len(counts) - boolToInt(tc.wantP > 0) - boolToInt(tc.wantS > 0); extra != 0 {
				t.Errorf("out carried readings from %d unexpected regions: %v", extra, counts)
			}
			waitGoroutines(t, base+2)
		})
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestNoPhantomReadings is the heart of it: every reading that comes out must
// be one a producer actually sent. A closed feed must contribute nothing.
func TestNoPhantomReadings(t *testing.T) {
	const n = 2000
	p := feed("primary", n, 32)
	s := feed("standby", 1, 0)
	out := make(chan Reading, 32)
	go MergeRegions(p, s, out)

	counts := make(map[string]int)
	for r := range out {
		if r.Region != "primary" && r.Region != "standby" {
			t.Fatalf("received a reading no producer sent: %+v", r)
		}
		counts[r.Region]++
	}
	if counts["primary"] != n {
		t.Errorf("primary readings = %d, want %d", counts["primary"], n)
	}
	if counts["standby"] != 1 {
		t.Errorf("standby readings = %d, want 1", counts["standby"])
	}
}

// TestValuesSurviveTheMerge checks the payloads themselves, not just the count:
// a zero value forwarded from a drained feed is detectable by content.
func TestValuesSurviveTheMerge(t *testing.T) {
	const n = 500
	p := feed("primary", n, 8)
	s := feed("standby", n, 8)
	out := make(chan Reading, 8)
	go MergeRegions(p, s, out)

	seen := map[string]map[int64]bool{
		"primary": {},
		"standby": {},
	}
	for r := range out {
		m, ok := seen[r.Region]
		if !ok {
			t.Fatalf("unknown region in %+v", r)
		}
		if m[r.Value] {
			t.Fatalf("reading %+v arrived twice", r)
		}
		m[r.Value] = true
	}
	for region, m := range seen {
		if len(m) != n {
			t.Errorf("%s: %d distinct readings, want %d", region, len(m), n)
		}
	}
}

// TestScaleAndGoroutineCeiling merges 100k readings under a bounded goroutine
// count and a small output buffer.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n = 50_000
	base := runtime.NumGoroutine()
	p := feed("primary", n, 128)
	s := feed("standby", n, 128)
	out := make(chan Reading, 128)

	go MergeRegions(p, s, out)

	var wg sync.WaitGroup
	wg.Add(1)
	var total, peak int
	go func() {
		defer wg.Done()
		i := 0
		for r := range out {
			if r.Region != "primary" && r.Region != "standby" {
				t.Errorf("phantom reading %+v", r)
				return
			}
			total++
			if i%4096 == 0 {
				if g := runtime.NumGoroutine(); g > peak {
					peak = g
				}
			}
			i++
		}
	}()
	wg.Wait()

	if want := 2 * n; total != want {
		t.Errorf("merged %d readings, want %d", total, want)
	}
	if limit := base + 6; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestAllocationBudget grades the merge as allocation-free per message.
func TestAllocationBudget(t *testing.T) {
	const n = 500
	avg := testing.AllocsPerRun(20, func() {
		p := feed("primary", n, 64)
		s := feed("standby", n, 64)
		out := make(chan Reading, 64)
		go MergeRegions(p, s, out)
		for range out {
		}
	})
	// three channels, three goroutines, and nothing per reading.
	if limit := 64.0; avg > limit {
		t.Errorf("%.0f allocations per run for %d readings, want <= %.0f — the merge must not allocate per message", avg, 2*n, limit)
	}
}
