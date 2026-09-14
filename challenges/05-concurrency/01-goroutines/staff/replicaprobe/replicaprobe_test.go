package replicaprobe

import (
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestLagsKeepsReplicaOrder(t *testing.T) {
	cases := []struct {
		name     string
		replicas []int
		want     []int
	}{
		{"empty", nil, []int{}},
		{"single", []int{7}, []int{7}},
		{"ordered", []int{7, 8, 9}, []int{7, 8, 9}},
		{"unsorted", []int{40, 10, 30, 20}, []int{40, 10, 30, 20}},
		{"duplicates", []int{5, 5, 5}, []int{5, 5, 5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Lags(tc.replicas, func(r int) int { return r })
			if len(got) != len(tc.want) {
				t.Fatalf("Lags() length = %d, want %d (%v)", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("Lags() = %v, want %v — the controller indexes this by "+
						"replica position", got, tc.want)
				}
			}
		})
	}
}

// TestLagsUnderPressure is the scale test: 100_000 replicas probed at once must
// still produce exactly one lag per replica, in order, with no goroutine left
// behind.
func TestLagsUnderPressure(t *testing.T) {
	const replicas = 100_000

	base := runtime.NumGoroutine()

	rs := make([]int, replicas)
	for i := range rs {
		rs[i] = i * 3
	}

	got := Lags(rs, func(r int) int { return r + 1 })

	if len(got) != replicas {
		t.Fatalf("Lags() returned %d lags for %d replicas — results were lost on the "+
			"way out", len(got), replicas)
	}
	for i := range rs {
		if want := rs[i] + 1; got[i] != want {
			t.Fatalf("lag %d = %d, want %d — results are not in replica order", i, got[i], want)
		}
	}

	settle(t, "the probe goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
