package telemetryretry

import (
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

var errSinkBusy = errors.New("sink busy")

// sender fails a sink until the attempt number reaches needed[sink].
func sender(needed map[string]int, calls *int64) func(string, int) error {
	return func(sink string, attempt int) error {
		atomic.AddInt64(calls, 1)
		if attempt < needed[sink] {
			return errSinkBusy
		}
		return nil
	}
}

func TestFlushSinks(t *testing.T) {
	cases := []struct {
		name        string
		sinks       []string
		maxAttempts int
		needed      map[string]int
		want        []int
	}{
		{"all_first_try", []string{"kafka", "s3"}, 3, nil, []int{1, 1}},
		{"one_needs_a_retry", []string{"kafka", "s3"}, 3, map[string]int{"s3": 2}, []int{1, 2}},
		{"exhausts_attempts", []string{"kafka", "s3"}, 3, map[string]int{"s3": 9}, []int{1, 3}},
		{"succeeds_on_last_attempt", []string{"loki"}, 2, map[string]int{"loki": 2}, []int{2}},
		{"no_attempts_allowed", []string{"kafka", "s3"}, 0, nil, []int{0, 0}},
		{"no_sinks", nil, 3, nil, []int{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := FlushSinks(tc.sinks, tc.maxAttempts, sender(tc.needed, &calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("FlushSinks(%v, %d) = %v, want %v", tc.sinks, tc.maxAttempts, got, tc.want)
			}
			var want int64
			for _, n := range tc.want {
				want += int64(n)
			}
			if calls != want {
				t.Errorf("send called %d times, want %d", calls, want)
			}
		})
	}
}
