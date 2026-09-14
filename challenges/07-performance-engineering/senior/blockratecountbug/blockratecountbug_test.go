package blockratecountbug

import (
	"math"
	"testing"
)

func TestRateOneIsUnchanged(t *testing.T) {
	got := Estimate([]Sample{{"a", 2, 100}}, 1)
	if len(got) != 1 || got[0].Events != 2 || got[0].DelayNS != 100 {
		t.Errorf("Estimate = %+v, want events 2 delay 100", got)
	}
}

func TestEventsAreScaledByTheRate(t *testing.T) {
	got := Estimate([]Sample{{"a", 2, 100}}, 10)
	if got[0].Events != 20 {
		t.Errorf("Events = %d, want 20 — the sampled count was reported as the real count", got[0].Events)
	}
	if got[0].DelayNS != 1000 {
		t.Errorf("DelayNS = %d, want 1000", got[0].DelayNS)
	}
}

func TestMeanDelayIsRateIndependent(t *testing.T) {
	// Scaling both totals by the same rate must leave the mean untouched.
	a := Estimate([]Sample{{"a", 4, 200}}, 1)[0]
	b := Estimate([]Sample{{"a", 4, 200}}, 100)[0]
	if math.Abs(MeanDelayNS(a)-MeanDelayNS(b)) > 1e-9 {
		t.Errorf("mean delay = %v at rate 1 and %v at rate 100, want the same", MeanDelayNS(a), MeanDelayNS(b))
	}
}

func TestSitesAreAggregated(t *testing.T) {
	got := Estimate([]Sample{
		{"a", 1, 10},
		{"b", 1, 50},
		{"a", 3, 40},
	}, 2)
	if len(got) != 2 {
		t.Fatalf("got %d sites, want 2", len(got))
	}
	if got[0].Site != "a" || got[0].DelayNS != 100 || got[0].Events != 8 {
		t.Errorf("first site = %+v, want a with 8 events and 100ns", got[0])
	}
	if got[1].Site != "b" || got[1].Events != 2 {
		t.Errorf("second site = %+v, want b with 2 events", got[1])
	}
}

func TestEmptyAndNonPositiveRate(t *testing.T) {
	if got := Estimate(nil, 10); len(got) != 0 {
		t.Errorf("Estimate(nil) = %v, want none", got)
	}
	got := Estimate([]Sample{{"a", 2, 100}}, 0)
	if got[0].Events != 2 {
		t.Errorf("Events at rate 0 = %d, want 2", got[0].Events)
	}
}
