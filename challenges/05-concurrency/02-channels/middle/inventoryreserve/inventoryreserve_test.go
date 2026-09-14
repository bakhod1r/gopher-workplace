package inventoryreserve

import (
	"reflect"
	"sync/atomic"
	"testing"
)

func TestReserveStock(t *testing.T) {
	cases := []struct {
		name    string
		skus    []string
		workers int
		want    []int
	}{
		{"two_workers_keep_order", []string{"A", "BB", "CCC", "DDDD"}, 2, []int{1, 2, 3, 4}},
		{"single_worker", []string{"A", "BB", "CCC"}, 1, []int{1, 2, 3}},
		{"more_workers_than_skus", []string{"A", "BB"}, 9, []int{1, 2}},
		{"zero_workers_means_one", []string{"AA", "B"}, 0, []int{2, 1}},
		{"negative_workers_means_one", []string{"AAA"}, -4, []int{3}},
		{"empty_input", nil, 3, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReserveStock(tc.skus, tc.workers, func(sku string) int { return len(sku) })
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ReserveStock = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEverySkuIsReservedExactlyOnce(t *testing.T) {
	skus := make([]string, 200)
	for i := range skus {
		skus[i] = string(rune('a' + i%26))
	}
	var calls int64
	got := ReserveStock(skus, 8, func(string) int {
		atomic.AddInt64(&calls, 1)
		return 1
	})
	if calls != 200 {
		t.Errorf("reserve called %d times, want 200", calls)
	}
	if len(got) != 200 {
		t.Fatalf("len = %d, want 200", len(got))
	}
	for i, q := range got {
		if q != 1 {
			t.Fatalf("quantity[%d] = %d, want 1", i, q)
		}
	}
}

func TestWorkersRunConcurrently(t *testing.T) {
	const workers = 4
	gate := make(chan struct{})
	arrived := make(chan struct{}, workers)

	skus := []string{"a", "b", "c", "d"}
	done := make(chan []int, 1)
	go func() {
		done <- ReserveStock(skus, workers, func(string) int {
			arrived <- struct{}{}
			<-gate
			return 7
		})
	}()

	for i := 0; i < workers; i++ {
		<-arrived // all four must be in flight before any returns
	}
	close(gate)

	got := <-done
	want := []int{7, 7, 7, 7}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReserveStock = %v, want %v", got, want)
	}
}
