package tokenbucket

import (
	"fmt"
	"testing"
)

func TestGrantTokens(t *testing.T) {
	cases := []struct {
		name     string
		requests int
		capacity int
		workers  int
		want     int
	}{
		{"no_requests", 0, 10, 4, 0},
		{"no_capacity", 100, 0, 4, 0},
		{"no_workers", 100, 10, 0, 0},
		{"capacity_exceeds_demand", 3, 10, 1, 3},
		{"demand_exceeds_capacity", 100, 7, 1, 7},
		{"single_token", 50, 1, 1, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GrantTokens(tc.requests, tc.capacity, tc.workers); got != tc.want {
				t.Fatalf("GrantTokens(%d, %d, %d) = %d, want %d", tc.requests, tc.capacity, tc.workers, got, tc.want)
			}
		})
	}
}

// TestGrantTokensNeverOverGrants is the graded constraint: under a burst the
// bucket must still hand out exactly capacity tokens. Testing the budget with
// one atomic operation and spending it with another leaves a window in which
// every worker sees the same last token.
func TestGrantTokensNeverOverGrants(t *testing.T) {
	const requests = 200_000

	for _, capacity := range []int{1, 100, 10_000} {
		for _, workers := range []int{2, 8, 32} {
			t.Run(fmt.Sprintf("cap%d_workers%d", capacity, workers), func(t *testing.T) {
				got := GrantTokens(requests, capacity, workers)
				if got > capacity {
					t.Fatalf("granted %d tokens against a capacity of %d — %d requests were admitted over quota", got, capacity, got-capacity)
				}
				if got != capacity {
					t.Fatalf("granted %d tokens, want %d — the bucket must be spent exactly", got, capacity)
				}
			})
		}
	}
}
