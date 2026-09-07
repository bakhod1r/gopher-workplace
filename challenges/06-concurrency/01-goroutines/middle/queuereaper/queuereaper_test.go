package queuereaper

import (
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
)

var errQueueLocked = errors.New("queue locked by consumer")

// reaper reaps len(queue) messages, refuses anything named "locked", and
// records the peak number of concurrent purges.
func reaper(live, peak *int64) func(string) (int, error) {
	return func(queue string) (int, error) {
		n := atomic.AddInt64(live, 1)
		for {
			old := atomic.LoadInt64(peak)
			if n <= old || atomic.CompareAndSwapInt64(peak, old, n) {
				break
			}
		}
		defer atomic.AddInt64(live, -1)
		if queue == "locked" {
			return 0, errQueueLocked
		}
		return len(queue), nil
	}
}

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("q%d", i)
	}
	return out
}

func TestPurgeQueues(t *testing.T) {
	cases := []struct {
		name        string
		queues      []string
		maxParallel int
		wantReaped  int
		wantFailed  []string
	}{
		{"all_purged", []string{"ab", "cde"}, 2, 5, []string{}},
		{"one_locked", []string{"ab", "locked"}, 2, 2, []string{"locked"}},
		{"limit_one_is_sequential", names(6), 1, 12, []string{}},
		{"limit_below_input", names(9), 3, 18, []string{}},
		{"unlimited", names(4), 0, 8, []string{}},
		{"no_queues", nil, 4, 0, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var live, peak int64
			reapedCount, failed := PurgeQueues(tc.queues, tc.maxParallel, reaper(&live, &peak))
			if reapedCount != tc.wantReaped {
				t.Errorf("reaped = %d, want %d", reapedCount, tc.wantReaped)
			}
			if !reflect.DeepEqual(failed, tc.wantFailed) {
				t.Errorf("failed = %v, want %v", failed, tc.wantFailed)
			}
			if tc.maxParallel > 0 && peak > int64(tc.maxParallel) {
				t.Errorf("peak concurrency = %d, want <= %d", peak, tc.maxParallel)
			}
			if live != 0 {
				t.Errorf("%d purges still in flight after return", live)
			}
		})
	}
}
