package allocceilingbug

import "testing"

func TestAggregateSums(t *testing.T) {
	a := NewAggregator(2)
	got := a.Aggregate([]Sample{{0, 5}, {1, 7}, {2, 3}})
	if len(got) != 2 || got[0] != 8 || got[1] != 7 {
		t.Errorf("Aggregate = %v, want [8 7]", got)
	}
}

func TestTotalAndBusiest(t *testing.T) {
	a := NewAggregator(3)
	if got := a.Total([]Sample{{0, 1}, {1, 2}, {2, 9}}); got != 12 {
		t.Errorf("Total = %d, want 12", got)
	}
	if got := a.Busiest([]Sample{{0, 1}, {2, 9}}); got != 2 {
		t.Errorf("Busiest = %d, want 2", got)
	}
	if got := a.Busiest(nil); got != -1 {
		t.Errorf("Busiest(nil) = %d, want -1", got)
	}
}

func TestAggregateResetsBetweenCalls(t *testing.T) {
	a := NewAggregator(2)
	a.Aggregate([]Sample{{0, 100}, {1, 100}})
	got := a.Aggregate([]Sample{{0, 1}})
	if got[0] != 1 || got[1] != 0 {
		t.Errorf("second Aggregate = %v, want [1 0] — the scratch buffer kept the previous batch", got)
	}
}

func TestAggregateReusesTheScratchBuffer(t *testing.T) {
	a := NewAggregator(8)
	first := a.Aggregate([]Sample{{0, 1}})
	second := a.Aggregate([]Sample{{0, 2}})
	if &first[0] != &second[0] {
		t.Errorf("Aggregate returned a different backing array on the second call — the documented contract is one reused scratch buffer")
	}
}

func TestAggregateHoldsItsAllocationCeiling(t *testing.T) {
	a := NewAggregator(64)
	samples := make([]Sample, 1024)
	for i := range samples {
		samples[i] = Sample{Bucket: i, Value: int64(i)}
	}
	// Warm the aggregator so any one-time growth is out of the way.
	for i := 0; i < 5; i++ {
		a.Aggregate(samples)
	}
	avg := testing.AllocsPerRun(200, func() {
		a.Aggregate(samples)
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — Aggregate allocates a fresh bucket slice on every call", avg)
	}
}

func TestAggregateAtScale(t *testing.T) {
	const n = 100_000
	a := NewAggregator(16)
	samples := make([]Sample, n)
	var want int64
	for i := range samples {
		samples[i] = Sample{Bucket: i, Value: int64(i % 7)}
		want += int64(i % 7)
	}
	avg := testing.AllocsPerRun(20, func() {
		a.Aggregate(samples)
	})
	if avg > 0 {
		t.Errorf("AllocsPerRun at n=%d = %v, want 0 — a per-call allocation does not scale", n, avg)
	}
	if got := a.Total(samples); got != want {
		t.Errorf("Total at n=%d = %d, want %d", n, got, want)
	}
}
