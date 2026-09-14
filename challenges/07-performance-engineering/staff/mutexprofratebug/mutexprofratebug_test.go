package mutexprofratebug

import (
	"strconv"
	"testing"
)

// sampled builds the profile that a collector running at the given rate would
// have produced for a workload of contentions events, each blocking for
// cyclesEach cycles, spread evenly over sites sites.
func sampled(sites int, contentions, cyclesEach, rate int64) []Record {
	recs := make([]Record, 0, sites)
	per := contentions / int64(sites) / rate
	for i := 0; i < sites; i++ {
		recs = append(recs, Record{
			Site:   "site-" + strconv.Itoa(i),
			Count:  per,
			Cycles: per * cyclesEach,
		})
	}
	return recs
}

func TestEmptyProfile(t *testing.T) {
	s := Aggregate(nil, 100)
	if s.Contentions != 0 || s.Cycles != 0 {
		t.Errorf("Aggregate(nil, 100) = %+v, want zero", s)
	}
	if s.AvgCyclesPerContention() != 0 {
		t.Errorf("AvgCyclesPerContention = %d, want 0", s.AvgCyclesPerContention())
	}
}

// An unsampled profile needs no scaling, so this one passes with the bug.
func TestRateOneNeedsNoScaling(t *testing.T) {
	s := Aggregate([]Record{{"a", 10, 500}}, 1)
	if s.Contentions != 10 || s.Cycles != 500 {
		t.Errorf("Aggregate at rate 1 = %+v, want {10 500}", s)
	}
	if s.BlockedNanos() != 250 {
		t.Errorf("BlockedNanos = %d, want 250", s.BlockedNanos())
	}
}

func TestSampledProfileScalesCycles(t *testing.T) {
	s := Aggregate([]Record{{"a", 10, 500}}, 100)
	if s.Contentions != 1000 {
		t.Errorf("Contentions = %d, want 1000", s.Contentions)
	}
	if s.Cycles != 50000 {
		t.Errorf("Cycles = %d, want 50000 — the blocked cycles were left at their sampled value while the count was scaled up", s.Cycles)
	}
	if s.BlockedNanos() != 25000 {
		t.Errorf("BlockedNanos = %d, want 25000", s.BlockedNanos())
	}
}

func TestAverageIsRateIndependent(t *testing.T) {
	const (
		sites       = 64
		contentions = 6_400_000
		cyclesEach  = 50
	)
	base := Aggregate(sampled(sites, contentions, cyclesEach, 1), 1)
	if got := base.AvgCyclesPerContention(); got != cyclesEach {
		t.Fatalf("unsampled AvgCyclesPerContention = %d, want %d", got, cyclesEach)
	}
	for _, rate := range []int64{5, 100, 1000} {
		s := Aggregate(sampled(sites, contentions, cyclesEach, rate), rate)
		if got := s.AvgCyclesPerContention(); got != cyclesEach {
			t.Errorf("AvgCyclesPerContention at rate %d = %d, want %d — the ratio must not depend on the sampling rate", rate, got, cyclesEach)
		}
	}
}

func TestTotalsAreRateIndependentAtScale(t *testing.T) {
	const (
		sites       = 1000
		contentions = 100_000_000
		cyclesEach  = 40
	)
	base := Aggregate(sampled(sites, contentions, cyclesEach, 1), 1)
	s := Aggregate(sampled(sites, contentions, cyclesEach, 1000), 1000)
	if s.Contentions != base.Contentions {
		t.Errorf("Contentions at rate 1000 = %d, want %d", s.Contentions, base.Contentions)
	}
	if s.Cycles != base.Cycles {
		t.Errorf("Cycles at rate 1000 = %d, want %d — the estimate is off by a factor of the rate", s.Cycles, base.Cycles)
	}
	if s.BlockedNanos() != base.BlockedNanos() {
		t.Errorf("BlockedNanos at rate 1000 = %d, want %d", s.BlockedNanos(), base.BlockedNanos())
	}
}

func TestWorstSiteEstimate(t *testing.T) {
	recs := []Record{
		{"a", 10, 100},
		{"b", 2, 900},
		{"c", 10, 100},
	}
	site, cycles := Worst(recs, 50)
	if site != "b" {
		t.Errorf("Worst site = %q, want %q", site, "b")
	}
	if cycles != 45000 {
		t.Errorf("Worst cycles = %d, want 45000 — the reported estimate is still at sample scale", cycles)
	}
}
