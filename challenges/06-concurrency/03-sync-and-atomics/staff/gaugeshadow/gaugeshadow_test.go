package gaugeshadow

import (
	"runtime"
	"sync"
	"testing"
)

func TestGauge(t *testing.T) {
	cases := []struct {
		name string
		ops  func(g *Gauge)
		want int64
	}{
		{"zero_value", func(*Gauge) {}, 0},
		{"set", func(g *Gauge) { g.Set(7) }, 7},
		{"set_then_add", func(g *Gauge) { g.Set(7); g.Add(3) }, 10},
		{"add_from_zero", func(g *Gauge) { g.Add(5) }, 5},
		{"negative_delta", func(g *Gauge) { g.Set(10); g.Add(-4) }, 6},
		{"set_overwrites", func(g *Gauge) { g.Add(99); g.Set(1) }, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var g Gauge
			tc.ops(&g)
			if got := g.Get(); got != tc.want {
				t.Errorf("Get() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestAddReturnsTheNewValue(t *testing.T) {
	var g Gauge
	if got := g.Add(4); got != 4 {
		t.Errorf("Add(4) = %d, want 4", got)
	}
	if got := g.Add(-1); got != 3 {
		t.Errorf("Add(-1) = %d, want 3", got)
	}
}

// TestConcurrentReadersAndWriters is the pressure test: 100_000 updates while
// every other core scrapes the gauge. The reads must be synchronised with the
// writes — the race detector is what proves it — and no update may be lost.
func TestConcurrentReadersAndWriters(t *testing.T) {
	const updates = 100_000

	readers := runtime.GOMAXPROCS(0)
	if readers < 2 {
		readers = 2
	}

	var g Gauge
	start := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			<-start
			for {
				select {
				case <-stop:
					return
				default:
				}
				if v := g.Get(); v < 0 {
					t.Errorf("Get() = %d, want a non-negative depth", v)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < updates; i++ {
			g.Add(1)
		}
		close(stop)
	}()

	close(start)
	wg.Wait()

	if got := g.Get(); got != updates {
		t.Fatalf("Get() = %d, want %d — updates were lost", got, updates)
	}
}

// TestGaugeIsAllocationFree keeps the hot path free of heap traffic.
func TestGaugeIsAllocationFree(t *testing.T) {
	var g Gauge
	if allocs := testing.AllocsPerRun(1000, func() {
		g.Add(1)
		_ = g.Get()
	}); allocs != 0 {
		t.Errorf("gauge operations allocate %.1f times per run, want 0", allocs)
	}
}
