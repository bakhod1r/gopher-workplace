package shipmenttracker

import (
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
)

var errNoSuchTracking = errors.New("tracking number not found")

// carrier reports "delivered" for every id except "void", and records the peak
// number of concurrent lookups.
func carrier(live, peak, calls *int64) func(string) (string, error) {
	return func(id string) (string, error) {
		atomic.AddInt64(calls, 1)
		n := atomic.AddInt64(live, 1)
		for {
			old := atomic.LoadInt64(peak)
			if n <= old || atomic.CompareAndSwapInt64(peak, old, n) {
				break
			}
		}
		defer atomic.AddInt64(live, -1)
		if id == "void" {
			return "", errNoSuchTracking
		}
		return "delivered", nil
	}
}

func trackingIDs(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("1Z%d", i)
	}
	return out
}

func delivered(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "delivered"
	}
	return out
}

func TestTrackShipments(t *testing.T) {
	cases := []struct {
		name    string
		ids     []string
		workers int
		want    []string
	}{
		{"two_shipments", []string{"1Z1", "1Z2"}, 2, []string{"delivered", "delivered"}},
		{"unknown_in_the_middle", []string{"1Z1", "void", "1Z3"}, 2,
			[]string{"delivered", "unknown", "delivered"}},
		{"single_worker_is_sequential", trackingIDs(6), 1, delivered(6)},
		{"pool_smaller_than_input", trackingIDs(20), 3, delivered(20)},
		{"pool_larger_than_input", trackingIDs(2), 50, delivered(2)},
		{"workers_zero_defaults_to_one", trackingIDs(3), 0, delivered(3)},
		{"no_shipments", nil, 4, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var live, peak, calls int64
			got := TrackShipments(tc.ids, tc.workers, carrier(&live, &peak, &calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("TrackShipments(%v, %d) = %v, want %v", tc.ids, tc.workers, got, tc.want)
			}
			if calls != int64(len(tc.ids)) {
				t.Errorf("track called %d times, want %d", calls, len(tc.ids))
			}
			if tc.workers > 0 && peak > int64(tc.workers) {
				t.Errorf("peak concurrency = %d, want <= %d", peak, tc.workers)
			}
			if live != 0 {
				t.Errorf("%d lookups still in flight after return", live)
			}
		})
	}
}
