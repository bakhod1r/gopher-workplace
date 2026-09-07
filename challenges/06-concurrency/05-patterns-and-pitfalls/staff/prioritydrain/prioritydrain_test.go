package prioritydrain

import "testing"

const budget = 100_000

// fill returns a queue holding n jobs of the given priority.
func fill(priority string, n int) <-chan Job {
	q := make(chan Job, n)
	for i := 0; i < n; i++ {
		q <- Job{ID: i, Priority: priority}
	}
	return q
}

func TestServe(t *testing.T) {
	cases := []struct {
		name     string
		high     int
		low      int
		budget   int
		wantHigh int
		wantLow  int
	}{
		{"only_high", 8, 0, 8, 8, 0},
		{"only_low", 0, 8, 8, 0, 8},
		{"both_empty", 0, 0, 8, 0, 0},
		{"one_low_slot", 4, 4, 4, 3, 1},
		{"budget_beyond_the_work", 2, 1, 16, 2, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			served := 0
			high, low := Serve(fill("high", tc.high), fill("low", tc.low), tc.budget, func(Job) { served++ })

			if high != tc.wantHigh || low != tc.wantLow {
				t.Fatalf("Serve() = %d high, %d low; want %d high, %d low", high, low, tc.wantHigh, tc.wantLow)
			}
			if served != high+low {
				t.Errorf("run called %d times, want %d", served, high+low)
			}
		})
	}
}

// TestServeUnderSaturation is the load case: the high queue never runs dry, so
// only the fairness ratio can get the backfill served at all.
func TestServeUnderSaturation(t *testing.T) {
	high := fill("high", budget)
	low := fill("low", budget)

	gotHigh, gotLow := Serve(high, low, budget, func(Job) {})

	wantLow := budget / LowEvery
	if gotLow != wantLow {
		t.Fatalf("low queue served %d of %d slots, want %d — the backfill is starved while the high queue is saturated", gotLow, budget, wantLow)
	}
	if gotHigh != budget-wantLow {
		t.Errorf("high queue served %d, want %d", gotHigh, budget-wantLow)
	}
}
