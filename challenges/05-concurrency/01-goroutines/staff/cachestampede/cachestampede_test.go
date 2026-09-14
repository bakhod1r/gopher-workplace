package cachestampede

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func routes(n int) map[string]int {
	out := make(map[string]int, n)
	for i := 0; i < n; i++ {
		out[fmt.Sprintf("route-%d", i)] = i + 1
	}
	return out
}

func TestLookup(t *testing.T) {
	cases := []struct {
		name string
		key  string
		want int
	}{
		{"first_route", "route-0", 1},
		{"middle_route", "route-3", 4},
		{"last_route", "route-7", 8},
		{"unknown_route", "route-999", 0},
		{"empty_key", "", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var table RouteTable
			build := func() map[string]int { return routes(8) }
			if got := table.Lookup(tc.key, build); got != tc.want {
				t.Fatalf("Lookup(%q) = %d, want %d", tc.key, got, tc.want)
			}
			if got := table.Lookup(tc.key, build); got != tc.want {
				t.Fatalf("second Lookup(%q) = %d, want %d", tc.key, got, tc.want)
			}
		})
	}
}

// TestLookupBuildsOnce is the graded constraint: under a cold-start stampede the
// expensive build must run exactly once, and no lookup may observe a
// half-published table. An unsynchronised read of the ready flag gives neither
// guarantee.
func TestLookupBuildsOnce(t *testing.T) {
	const (
		goroutines = 64
		perWorker  = 2_000
	)

	var table RouteTable
	var builds atomic.Int64
	build := func() map[string]int {
		builds.Add(1)
		return routes(64)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	for w := 0; w < goroutines; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				key := fmt.Sprintf("route-%d", (w+i)%64)
				want := (w+i)%64 + 1
				if got := table.Lookup(key, build); got != want {
					t.Errorf("Lookup(%q) = %d, want %d", key, got, want)
					return
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()

	if got := builds.Load(); got != 1 {
		t.Fatalf("build ran %d times, want exactly 1 — the cold-start stampede was not serialised", got)
	}
}
