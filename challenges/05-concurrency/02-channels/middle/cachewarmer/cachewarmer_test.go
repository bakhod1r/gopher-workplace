package cachewarmer

import (
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestWarmKeys(t *testing.T) {
	cases := []struct {
		name    string
		keys    []string
		workers int
		want    map[string]string
	}{
		{"two_keys", []string{"a", "b"}, 2, map[string]string{"a": "A", "b": "B"}},
		{"duplicates_collapse", []string{"a", "a", "b"}, 2, map[string]string{"a": "A", "b": "B"}},
		{"single_worker", []string{"a", "b", "c"}, 1, map[string]string{"a": "A", "b": "B", "c": "C"}},
		{"more_workers_than_keys", []string{"a"}, 8, map[string]string{"a": "A"}},
		{"zero_workers_means_one", []string{"a", "b"}, 0, map[string]string{"a": "A", "b": "B"}},
		{"no_keys", nil, 4, map[string]string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := WarmKeys(tc.keys, tc.workers, strings.ToUpper)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WarmKeys = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDuplicateKeysAreLoadedOnce(t *testing.T) {
	var calls int64
	got := WarmKeys([]string{"a", "a", "a", "b"}, 3, func(k string) string {
		atomic.AddInt64(&calls, 1)
		return k
	})
	if calls != 2 {
		t.Errorf("load called %d times, want 2", calls)
	}
	if len(got) != 2 {
		t.Errorf("WarmKeys = %v, want 2 entries", got)
	}
}

func TestLargeFanOut(t *testing.T) {
	keys := make([]string, 0, 500)
	for i := 0; i < 500; i++ {
		keys = append(keys, string(rune('A'+i%26))+strings.Repeat("x", i%7))
	}
	got := WarmKeys(keys, 16, strings.ToLower)
	for _, k := range keys {
		if got[k] != strings.ToLower(k) {
			t.Fatalf("key %q = %q, want %q", k, got[k], strings.ToLower(k))
		}
	}
}

func TestWorkersRunConcurrently(t *testing.T) {
	const workers = 4
	gate := make(chan struct{})
	arrived := make(chan struct{}, workers)

	done := make(chan map[string]string, 1)
	go func() {
		done <- WarmKeys([]string{"a", "b", "c", "d"}, workers, func(k string) string {
			arrived <- struct{}{}
			<-gate
			return k
		})
	}()

	for i := 0; i < workers; i++ {
		<-arrived
	}
	close(gate)

	if got := <-done; len(got) != 4 {
		t.Errorf("WarmKeys = %v, want 4 entries", got)
	}
}
