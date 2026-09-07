package metricsrollup

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func samples(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i + 1
	}
	return out
}

func sum(in []int) int {
	total := 0
	for _, v := range in {
		total += v
	}
	return total
}

// barrier holds every goroutine until all n have arrived, so every increment
// races against every other one. It never blocks forever.
func barrier(n int) func(int) int {
	var arrived int64
	return func(v int) int {
		atomic.AddInt64(&arrived, 1)
		deadline := time.Now().Add(2 * time.Second)
		for atomic.LoadInt64(&arrived) < int64(n) && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		return v
	}
}

func TestRollupMetrics(t *testing.T) {
	cases := []struct {
		name    string
		samples []int
	}{
		{"empty", nil},
		{"single", samples(1)},
		{"small", samples(4)},
		{"medium", samples(64)},
		{"large", samples(256)},
		{"largest", samples(512)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := sum(tc.samples)
			got := RollupMetrics(tc.samples, barrier(len(tc.samples)))
			if got != want {
				t.Errorf("total = %d, want %d: increments were lost", got, want)
			}
		})
	}
}
