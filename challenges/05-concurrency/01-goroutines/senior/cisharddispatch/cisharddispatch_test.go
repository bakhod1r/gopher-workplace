package cisharddispatch

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		// Distinct lengths, so a report that names the wrong item is visible.
		out[i] = fmt.Sprintf("%0*d", i+1, 0)
	}
	return out
}

// barrier returns a work function that holds every goroutine until all n have
// arrived, so the fan-out is genuinely simultaneous. It never blocks forever.
func barrier(n int) func(string) int {
	var arrived int64
	return func(s string) int {
		atomic.AddInt64(&arrived, 1)
		deadline := time.Now().Add(2 * time.Second)
		for atomic.LoadInt64(&arrived) < int64(n) && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		return len(s)
	}
}

func TestDispatchShards(t *testing.T) {
	cases := []struct {
		name  string
		items []string
	}{
		{"empty", nil},
		{"single", items(1)},
		{"pair", items(2)},
		{"small_fanout", items(4)},
		{"wide_fanout", items(12)},
		{"widest_fanout", items(24)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DispatchShards(tc.items, barrier(len(tc.items)))
			if len(got) != len(tc.items) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.items))
			}
			for i, item := range tc.items {
				want := Report{Name: item, Count: len(item)}
				if got[i] != want {
					t.Errorf("reports[%d] = %+v, want %+v", i, got[i], want)
				}
			}
		})
	}
}
