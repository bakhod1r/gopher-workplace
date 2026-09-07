package metricsnapshot

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	cases := []struct {
		name  string
		names []string
		adds  [][2]int64 // {index, delta}
		want  []int64
	}{
		{"fresh_registry", []string{"a", "b"}, nil, []int64{0, 0}},
		{"single_add", []string{"a"}, [][2]int64{{0, 5}}, []int64{5}},
		{"two_series", []string{"a", "b"}, [][2]int64{{0, 5}, {1, 7}}, []int64{5, 7}},
		{"repeated_adds", []string{"a"}, [][2]int64{{0, 1}, {0, 2}, {0, 3}}, []int64{6}},
		{"negative_delta", []string{"a", "b"}, [][2]int64{{0, 10}, {0, -4}}, []int64{6, 0}},
		{"no_series", nil, nil, []int64{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRegistry(tc.names)
			for _, a := range tc.adds {
				r.Add(int(a[0]), a[1])
			}
			if got := r.Snapshot(); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Snapshot() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestScrapeDuringTraffic is the regression test: the scrape endpoint reads
// the gauges while request goroutines are still updating them.
func TestScrapeDuringTraffic(t *testing.T) {
	const (
		writers = 16
		adds    = 400
		scrapes = 400
	)
	r := NewRegistry([]string{"requests", "errors"})

	var negative atomic.Bool
	start := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		wg.Add(writers + 2)
		for i := 0; i < writers; i++ {
			go func(i int) {
				defer wg.Done()
				<-start
				for j := 0; j < adds; j++ {
					r.Add(i%2, 1)
				}
			}(i)
		}
		for s := 0; s < 2; s++ {
			go func() {
				defer wg.Done()
				<-start
				for j := 0; j < scrapes; j++ {
					for _, v := range r.Snapshot() {
						if v < 0 {
							negative.Store(true)
						}
					}
				}
			}()
		}
		close(start)
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("scrape deadlocked: Snapshot locked a copy of a gauge instead of the gauge itself")
	}
	if negative.Load() {
		t.Error("Snapshot() observed a negative gauge value")
	}

	got := r.Snapshot()
	want := []int64{int64(writers / 2 * adds), int64(writers / 2 * adds)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Snapshot() = %v, want %v", got, want)
	}
}
