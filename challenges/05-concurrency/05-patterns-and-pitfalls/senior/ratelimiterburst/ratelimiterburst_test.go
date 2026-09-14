package ratelimiterburst

import (
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func call(req string) string { return "resp:" + req }

func TestCallUpstream(t *testing.T) {
	cases := []struct {
		name     string
		requests []string
		limit    int
		want     []string
	}{
		{"serial", []string{"a", "b"}, 1, []string{"resp:a", "resp:b"}},
		{"limit_above_count", []string{"a"}, 4, []string{"resp:a"}},
		{"order_preserved", []string{"z", "a", "m"}, 2, []string{"resp:z", "resp:a", "resp:m"}},
		{"limit_floored", []string{"a", "b"}, 0, []string{"resp:a", "resp:b"}},
		{"no_requests", nil, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CallUpstream(tc.requests, tc.limit, call)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("CallUpstream() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestCallUpstreamHoldsTheLimit pins the upstream contract. The injected call
// releases everybody as soon as more than limit of them are in flight, so a
// limiter that lets requests through when it is full is caught immediately
// rather than by luck.
func TestCallUpstreamHoldsTheLimit(t *testing.T) {
	const n, limit = 32, 3

	requests := make([]string, n)
	for i := range requests {
		requests[i] = "r" + strconv.Itoa(i)
	}

	gate := make(chan struct{})
	var once sync.Once
	var live, peak atomic.Int64

	got := CallUpstream(requests, limit, func(req string) string {
		cur := live.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		if cur > limit {
			once.Do(func() { close(gate) })
		}

		select {
		case <-gate:
		case <-time.After(150 * time.Millisecond):
		}

		live.Add(-1)
		return call(req)
	})

	if len(got) != n {
		t.Fatalf("got %d responses, want %d", len(got), n)
	}
	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrent calls = %d, want <= %d — the limiter lets requests through when it is full", p, limit)
	}
}
