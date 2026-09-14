package cachewarmer

import (
	"reflect"
	"sort"
	"strconv"
	"sync/atomic"
	"testing"
)

func warm(key string) string { return "hot:" + key }

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestWarmCache(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name    string
		done    <-chan struct{}
		keys    []string
		workers int
		want    WarmReport
	}{
		{"one_duplicate", open, []string{"a", "b", "a"}, 2,
			WarmReport{Warmed: []string{"hot:a", "hot:b"}, Duplicates: 1}},
		{"no_duplicates", open, []string{"c", "a", "b"}, 3,
			WarmReport{Warmed: []string{"hot:a", "hot:b", "hot:c"}, Duplicates: 0}},
		{"all_the_same_key", open, []string{"a", "a", "a", "a"}, 2,
			WarmReport{Warmed: []string{"hot:a"}, Duplicates: 3}},
		{"single_worker", open, []string{"p", "q"}, 1,
			WarmReport{Warmed: []string{"hot:p", "hot:q"}, Duplicates: 0}},
		{"worker_count_floored", open, []string{"solo"}, 0,
			WarmReport{Warmed: []string{"hot:solo"}, Duplicates: 0}},
		{"nothing_requested", open, nil, 4,
			WarmReport{Warmed: []string{}, Duplicates: 0}},
		{"warmup_cancelled", closedDone(), []string{"a", "b"}, 2,
			WarmReport{Warmed: []string{}, Duplicates: 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := WarmCache(tc.done, tc.keys, tc.workers, warm)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WarmCache() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestWarmCacheFetchesEachKeyOnce(t *testing.T) {
	const unique, copies = 300, 3

	var keys []string
	var want []string
	for c := 0; c < copies; c++ {
		for i := 0; i < unique; i++ {
			keys = append(keys, "key-"+strconv.Itoa(i))
		}
	}
	for i := 0; i < unique; i++ {
		want = append(want, warm("key-"+strconv.Itoa(i)))
	}
	sort.Strings(want)

	open := make(chan struct{})
	defer close(open)

	var calls atomic.Int64
	got := WarmCache(open, keys, 8, func(k string) string {
		calls.Add(1)
		return warm(k)
	})

	if calls.Load() != unique {
		t.Errorf("warm called %d times, want %d — duplicates must never reach the origin", calls.Load(), unique)
	}
	if got.Duplicates != unique*(copies-1) {
		t.Errorf("Duplicates = %d, want %d", got.Duplicates, unique*(copies-1))
	}
	if !reflect.DeepEqual(got.Warmed, want) {
		t.Fatalf("warmed %d entries, want %d unique ones sorted", len(got.Warmed), len(want))
	}
}
