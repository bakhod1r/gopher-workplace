package cacheloadlock

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func load(id string) string { return "p:" + id }

// warm runs WarmProfiles with a bound so a self-deadlock fails the test
// instead of hanging until the timeout kills the binary.
func warm(t *testing.T, ids []string, workers int) map[string]string {
	t.Helper()

	var got map[string]string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = WarmProfiles(ids, workers, load)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("WarmProfiles did not return within 5s: a goroutine is waiting for a mutex it already holds")
		return nil
	}
}

func TestWarmProfiles(t *testing.T) {
	cases := []struct {
		name    string
		ids     []string
		workers int
		want    map[string]string
	}{
		{"two_ids", []string{"u1", "u2"}, 2,
			map[string]string{"u1": "p:u1", "u2": "p:u2"}},
		{"duplicate_id", []string{"u1", "u1"}, 2,
			map[string]string{"u1": "p:u1"}},
		{"single_worker", []string{"u1", "u2", "u3"}, 1,
			map[string]string{"u1": "p:u1", "u2": "p:u2", "u3": "p:u3"}},
		{"worker_count_floored", []string{"solo"}, 0,
			map[string]string{"solo": "p:solo"}},
		{"no_ids", nil, 2, map[string]string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := warm(t, tc.ids, tc.workers)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("WarmProfiles() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWarmProfilesLoadsEachIDOnce(t *testing.T) {
	const unique, copies = 200, 3

	var ids []string
	want := make(map[string]string, unique)
	for c := 0; c < copies; c++ {
		for i := 0; i < unique; i++ {
			id := "u" + strconv.Itoa(i)
			ids = append(ids, id)
			want[id] = load(id)
		}
	}

	got := warm(t, ids, 6)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cache holds %d profiles, want %d", len(got), len(want))
	}
}
