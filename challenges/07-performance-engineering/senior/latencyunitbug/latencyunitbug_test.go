package latencyunitbug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestMillis(t *testing.T) {
	cases := []struct {
		ns   int64
		want float64
	}{
		{1_500_000, 1.5},
		{1_000_000, 1},
		{1_000_000_000, 1000},
		{0, 0},
		{500_000, 0.5},
	}
	for _, c := range cases {
		if got := Millis(c.ns); !near(got, c.want) {
			t.Errorf("Millis(%d) = %v, want %v", c.ns, got, c.want)
		}
	}
}

func TestFormat(t *testing.T) {
	if got := Format(1_500_000); got != "1.50ms" {
		t.Errorf("Format = %q, want %q", got, "1.50ms")
	}
	if got := Format(250_000_000); got != "250.00ms" {
		t.Errorf("Format = %q, want %q", got, "250.00ms")
	}
}

func TestOverBudget(t *testing.T) {
	// A 250ms request against a 100ms budget is over.
	if !OverBudget(250_000_000, 100) {
		t.Error("OverBudget = false, want true — 250ms exceeds a 100ms budget")
	}
	if OverBudget(50_000_000, 100) {
		t.Error("OverBudget = true, want false")
	}
	if OverBudget(100_000_000, 100) {
		t.Error("OverBudget at exactly the budget = true, want false — the limit is inclusive")
	}
}

func TestSubMillisecondDurations(t *testing.T) {
	if got := Millis(1000); !near(got, 0.001) {
		t.Errorf("Millis(1000ns) = %v, want 0.001", got)
	}
}
