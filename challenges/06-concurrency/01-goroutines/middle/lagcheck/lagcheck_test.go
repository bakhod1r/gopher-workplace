package lagcheck

import (
	"sync/atomic"
	"testing"
)

// monitor reports lag[replica] on every sample except the last one, which
// returns the replica's spike, so the peak is not simply the first reading.
func monitor(lag, spike map[string]int, samples int, calls *int64) func(string, int) int {
	return func(replica string, i int) int {
		atomic.AddInt64(calls, 1)
		if i == samples-1 {
			if v, ok := spike[replica]; ok {
				return v
			}
		}
		return lag[replica]
	}
}

func TestWorstReplica(t *testing.T) {
	cases := []struct {
		name     string
		replicas []string
		samples  int
		lag      map[string]int
		spike    map[string]int
		wantName string
		wantLag  int
	}{
		{"clear_worst", []string{"eu-1", "us-1"}, 3,
			map[string]int{"eu-1": 40, "us-1": 900}, nil, "us-1", 900},
		{"peak_comes_from_a_spike", []string{"eu-1", "us-1"}, 3,
			map[string]int{"eu-1": 40, "us-1": 50}, map[string]int{"eu-1": 5000}, "eu-1", 5000},
		{"tie_breaks_lexicographically", []string{"us-1", "eu-1"}, 2,
			map[string]int{"us-1": 100, "eu-1": 100}, nil, "eu-1", 100},
		{"single_replica", []string{"eu-1"}, 4, map[string]int{"eu-1": 40}, nil, "eu-1", 40},
		{"negative_lag_readings", []string{"a", "b"}, 2,
			map[string]int{"a": -5, "b": -9}, nil, "a", -5},
		{"zero_samples", []string{"eu-1"}, 0, map[string]int{"eu-1": 40}, nil, "", 0},
		{"no_replicas", nil, 3, nil, nil, "", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			name, lag := WorstReplica(tc.replicas, tc.samples, monitor(tc.lag, tc.spike, tc.samples, &calls))
			if name != tc.wantName || lag != tc.wantLag {
				t.Fatalf("WorstReplica(%v, %d) = %q, %d, want %q, %d",
					tc.replicas, tc.samples, name, lag, tc.wantName, tc.wantLag)
			}
			var want int64
			if tc.samples > 0 {
				want = int64(len(tc.replicas) * tc.samples)
			}
			if calls != want {
				t.Errorf("sample called %d times, want %d", calls, want)
			}
		})
	}
}
