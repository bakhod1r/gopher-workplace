package apiratelimiter

import (
	"testing"
	"time"
)

const (
	rate   = 100
	window = time.Second
	step   = 10 * time.Millisecond
	steps  = 1_000 // ten windows of traffic
)

func TestLimiterBasics(t *testing.T) {
	cases := []struct {
		name    string
		rate    int
		drain   bool
		advance time.Duration
		calls   int
		want    int
	}{
		{"burst_of_exactly_rate", 5, false, 0, 5, 5},
		{"burst_above_rate", 5, false, 0, 8, 5},
		{"rate_below_one", 0, false, 0, 3, 1},
		{"no_refill_without_time", 5, true, 0, 5, 0},
		{"refill_after_a_full_window", 5, true, time.Second, 5, 5},
		{"refill_after_half_a_window", 5, true, time.Second / 2, 5, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Unix(0, 0)
			l := NewLimiter(tc.rate, time.Second, start)

			if tc.drain {
				for l.Allow(start) {
				}
			}

			now := start.Add(tc.advance)
			allowed := 0
			for i := 0; i < tc.calls; i++ {
				if l.Allow(now) {
					allowed++
				}
			}
			if allowed != tc.want {
				t.Errorf("allowed %d of %d requests, want %d", allowed, tc.calls, tc.want)
			}
		})
	}
}

// TestLimiterHasNoBoundaryBurst runs a client that always has a request ready
// and measures short spans, where a window reset shows up as the whole
// allowance landing in a few milliseconds. The opening allowance is spent
// first, so what is measured is purely how the limiter restores capacity.
func TestLimiterHasNoBoundaryBurst(t *testing.T) {
	start := time.Unix(0, 0)
	l := NewLimiter(rate, window, start)
	for l.Allow(start) { // spend the opening allowance
	}

	admitted := make([]int, steps) // admitted requests per 10ms step
	for i := 1; i < steps; i++ {
		now := start.Add(time.Duration(i) * step)
		for l.Allow(now) {
			admitted[i]++
		}
	}

	perWindow := int(window / step)
	span := perWindow / 10 // a tenth of a window
	limit := rate/10 + 2   // its fair share, plus rounding room

	for i := 0; i+span <= steps; i++ {
		sum := 0
		for j := i; j < i+span; j++ {
			sum += admitted[j]
		}
		if sum > limit {
			t.Fatalf("%d requests admitted in the %v starting at t=%v, want at most %d — the allowance is restored in one jump at the window boundary",
				sum, time.Duration(span)*step, time.Duration(i)*step, limit)
		}
	}

	total := 0
	for _, n := range admitted {
		total += n
	}
	if want := rate * (steps - 1) / perWindow; total < want-rate {
		t.Errorf("admitted %d requests over %d windows, want about %d — the limiter is too strict to be useful", total, steps/perWindow, want)
	}
}
