package gcbudgetscalebug

import "testing"

func TestSmallHeaps(t *testing.T) {
	if got := (Budget{LiveBytes: 4 << 20, GOGC: 100}).Target(); got != 8<<20 {
		t.Errorf("Target = %d, want %d", got, 8<<20)
	}
	if got := (Budget{LiveBytes: 1 << 20, GOGC: 50}).Target(); got != 1572864 {
		t.Errorf("Target = %d, want 1572864", got)
	}
}

func TestZeroAndNegativeLiveSet(t *testing.T) {
	if got := (Budget{LiveBytes: 0, GOGC: 100}).Target(); got != 0 {
		t.Errorf("Target = %d, want 0", got)
	}
	if got := (Budget{LiveBytes: -1, GOGC: 100}).Target(); got != 0 {
		t.Errorf("Target = %d, want 0", got)
	}
}

func TestTuneGOGCRoundTrips(t *testing.T) {
	if got := TuneGOGC(1<<20, 2<<20); got != 100 {
		t.Errorf("TuneGOGC = %d, want 100", got)
	}
}

func TestGigabyteHeap(t *testing.T) {
	b := Budget{LiveBytes: 8 << 30, GOGC: 100}
	want := int64(16) << 30
	if got := b.Target(); got != want {
		t.Errorf("Target for an 8GiB live set = %d, want %d — the heap goal was computed in a 32-bit intermediate", got, want)
	}
	if got := b.Headroom(); got != 8<<30 {
		t.Errorf("Headroom = %d, want %d", got, int64(8)<<30)
	}
}

func TestTargetGrowsWithTheLiveSet(t *testing.T) {
	var prev int64
	for shift := uint(20); shift <= 40; shift++ {
		b := Budget{LiveBytes: 1 << shift, GOGC: 100}
		got := b.Target()
		if got < b.LiveBytes {
			t.Fatalf("Target for a %d-byte live set = %d, which is below the live set itself", b.LiveBytes, got)
		}
		if got <= prev {
			t.Fatalf("Target for a %d-byte live set = %d, not above the previous %d — the budget stopped scaling", b.LiveBytes, got, prev)
		}
		prev = got
	}
}

func TestHeadroomIsNeverNegative(t *testing.T) {
	for _, live := range []int64{1 << 20, 1 << 30, 4 << 30, 64 << 30} {
		if got := (Budget{LiveBytes: live, GOGC: 100}).Headroom(); got < 0 {
			t.Errorf("Headroom for a %d-byte live set = %d, want a positive budget", live, got)
		}
	}
}
