package backpressuregate

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestGateWatermarks(t *testing.T) {
	cases := []struct {
		name     string
		high     int
		low      int
		wantHigh int
		wantLow  int
	}{
		{"typical", 8, 4, 8, 4},
		{"low_zero", 8, 0, 8, 0},
		{"high_clamped_from_zero", 0, 5, 1, 1},
		{"high_clamped_from_negative", -3, 2, 1, 1},
		{"low_clamped_to_high", 4, 9, 4, 4},
		{"low_clamped_from_negative", 4, -2, 4, 0},
		{"equal_watermarks", 3, 3, 3, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGate(tc.high, tc.low)
			if got := g.High(); got != tc.wantHigh {
				t.Errorf("High() = %d, want %d", got, tc.wantHigh)
			}
			if got := g.Low(); got != tc.wantLow {
				t.Errorf("Low() = %d, want %d", got, tc.wantLow)
			}
			if got := g.Depth(); got != 0 {
				t.Errorf("Depth() = %d, want 0", got)
			}
			if got := g.Peak(); got != 0 {
				t.Errorf("Peak() = %d, want 0", got)
			}
		})
	}
}

func TestGateAdmitRelease(t *testing.T) {
	g := NewGate(4, 2)
	for i := 1; i <= 3; i++ {
		if !g.Admit() {
			t.Fatalf("Admit() #%d = false, want true", i)
		}
		if got := g.Depth(); got != i {
			t.Errorf("Depth() = %d, want %d", got, i)
		}
	}
	g.Release()
	if got := g.Depth(); got != 2 {
		t.Errorf("Depth() after Release = %d, want 2", got)
	}
	if got := g.Peak(); got != 3 {
		t.Errorf("Peak() = %d, want 3", got)
	}
	// Releasing an empty gate must not drive the depth negative.
	g.Release()
	g.Release()
	g.Release()
	if got := g.Depth(); got != 0 {
		t.Errorf("Depth() after extra Releases = %d, want 0", got)
	}
}

func TestGateClose(t *testing.T) {
	g := NewGate(4, 2)
	if !g.Admit() {
		t.Fatal("Admit() before Close = false, want true")
	}
	g.Close()
	g.Close() // idempotent
	if g.Admit() {
		t.Error("Admit() after Close = true, want false")
	}
	g.Release()
	if got := g.Depth(); got != 0 {
		t.Errorf("Depth() = %d, want 0", got)
	}
}

// TestGateNeverExceedsHigh is the load test: far more producers than slots,
// each admitting and releasing repeatedly. The gate must never let the depth
// climb past the high watermark.
func TestGateNeverExceedsHigh(t *testing.T) {
	const high, low, workers, perWorker = 6, 3, 40, 30
	g := NewGate(high, low)

	var done atomic.Int64
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				if !g.Admit() {
					t.Error("Admit() = false, want true")
					return
				}
				if d := g.Depth(); d > high {
					t.Errorf("Depth() = %d, exceeds high watermark %d", d, high)
					g.Release()
					return
				}
				done.Add(1)
				g.Release()
			}
		}()
	}
	close(start)
	wg.Wait()

	if got, want := done.Load(), int64(workers*perWorker); got != want {
		t.Errorf("completed %d units of work, want %d", got, want)
	}
	if got := g.Depth(); got != 0 {
		t.Errorf("Depth() after drain = %d, want 0", got)
	}
	if got := g.Peak(); got > high {
		t.Errorf("Peak() = %d, exceeds high watermark %d", got, high)
	}
	if got := g.Peak(); got < 1 {
		t.Errorf("Peak() = %d, want at least 1", got)
	}
}

// TestGateCloseWakesBlockedProducers fills the gate, parks producers against
// it, and closes: every blocked producer must return false rather than hang.
func TestGateCloseWakesBlockedProducers(t *testing.T) {
	const high, blocked = 2, 16
	g := NewGate(high, 1)

	for i := 0; i < high; i++ {
		if !g.Admit() {
			t.Fatalf("priming Admit() #%d = false, want true", i)
		}
	}

	var refused atomic.Int64
	var wg sync.WaitGroup
	wg.Add(blocked)
	for i := 0; i < blocked; i++ {
		go func() {
			defer wg.Done()
			if !g.Admit() {
				refused.Add(1)
			} else {
				g.Release()
			}
		}()
	}

	g.Close()
	wg.Wait()

	if got := refused.Load(); got != blocked {
		t.Errorf("%d producers were refused, want %d", got, blocked)
	}
}
