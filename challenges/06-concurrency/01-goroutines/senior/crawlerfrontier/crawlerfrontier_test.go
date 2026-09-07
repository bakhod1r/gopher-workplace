package crawlerfrontier

import (
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var errFailed = errors.New("item failed")

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("item-%d", i)
	}
	return out
}

// saturating returns a work function that parks until the pool is full — that
// is, until want goroutines are inside it — and records the peak occupancy. It
// gives up after a bounded window so a correct implementation always finishes.
func saturating(want int, live, peak *int64) func(string) error {
	return func(string) error {
		n := atomic.AddInt64(live, 1)
		for {
			old := atomic.LoadInt64(peak)
			if n <= old || atomic.CompareAndSwapInt64(peak, old, n) {
				break
			}
		}
		deadline := time.Now().Add(500 * time.Millisecond)
		for atomic.LoadInt64(live) < int64(want) && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		atomic.AddInt64(live, -1)
		return nil
	}
}

func TestCrawlFrontier(t *testing.T) {
	cases := []struct {
		name  string
		items []string
		limit int
	}{
		{"empty", nil, 4},
		{"single_slot", items(16), 1},
		{"small_budget", items(32), 2},
		{"medium_budget", items(48), 4},
		{"non_positive_budget", items(16), 0},
		{"budget_over_input", items(3), 16},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.limit
			if want < 1 {
				want = 1
			}
			if want > len(tc.items) {
				want = len(tc.items)
			}
			var live, peak int64
			got := CrawlFrontier(tc.items, tc.limit, saturating(want, &live, &peak))
			if len(got) != len(tc.items) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.items))
			}
			for i, err := range got {
				if err != nil {
					t.Errorf("errs[%d] = %v, want nil", i, err)
				}
			}
			if limit := int64(want); peak > limit {
				t.Errorf("peak concurrency = %d, want <= %d: the budget is not enforced", peak, limit)
			}
			if live != 0 {
				t.Errorf("%d workers still running after return", live)
			}
		})
	}
}
