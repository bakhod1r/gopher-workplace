package blockprofscalebug

import "testing"

func TestTotalDelaySmallProfile(t *testing.T) {
	got := TotalDelay([]Sample{{"a", 2, 100}, {"b", 1, 5}})
	if got != 205 {
		t.Errorf("TotalDelay = %d, want 205", got)
	}
	if got := TotalDelay(nil); got != 0 {
		t.Errorf("TotalDelay(nil) = %d, want 0", got)
	}
}

func TestDelayBySite(t *testing.T) {
	by := DelayBySite([]Sample{{"a", 2, 100}, {"a", 1, 50}, {"b", 1, 7}})
	if by["a"] != 250 {
		t.Errorf("DelayBySite[a] = %d, want 250", by["a"])
	}
	if by["b"] != 7 {
		t.Errorf("DelayBySite[b] = %d, want 7", by["b"])
	}
}

func TestTopSite(t *testing.T) {
	if got := TopSite([]Sample{{"a", 1, 10}, {"b", 1, 99}}); got != "b" {
		t.Errorf("TopSite = %q, want %q", got, "b")
	}
	if got := TopSite(nil); got != "" {
		t.Errorf("TopSite(nil) = %q, want empty", got)
	}
}

func TestTotalDelayAtProductionScale(t *testing.T) {
	const n = 100_000
	samples := make([]Sample, n)
	var want int64
	for i := range samples {
		samples[i] = Sample{Site: "s", Count: 3, Nanos: 250_000}
		want += 3 * 250_000
	}
	if got := TotalDelay(samples); got != want {
		t.Errorf("TotalDelay over %d samples = %d, want %d — the running total is being truncated to 32 bits", n, got, want)
	}
}

func TestTotalDelayIsMonotonic(t *testing.T) {
	samples := make([]Sample, 0, 40_000)
	var prev int64 = -1
	for step := 0; step < 40; step++ {
		for j := 0; j < 1_000; j++ {
			samples = append(samples, Sample{Site: "s", Count: 1, Nanos: 200_000})
		}
		got := TotalDelay(samples)
		if got < prev {
			t.Fatalf("TotalDelay went backwards at %d samples: %d after %d — the running total wrapped around", len(samples), got, prev)
		}
		prev = got
	}
}

func TestSingleHugeSiteFitsIn64Bits(t *testing.T) {
	got := TotalDelay([]Sample{{"a", 1_000_000, 1_000_000}})
	if got != 1_000_000_000_000 {
		t.Errorf("TotalDelay = %d, want 1000000000000 — one long-blocked site does not fit in 32 bits", got)
	}
}
