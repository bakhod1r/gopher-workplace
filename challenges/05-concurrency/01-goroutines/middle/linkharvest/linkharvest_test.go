package linkharvest

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// graph is a tree with one diamond at equal depth (/a and /b both link to /shared),
// so the visited set does not depend on which goroutine claims a page first.
var graph = map[string][]string{
	"/":       {"/a", "/b"},
	"/a":      {"/shared", "/a1"},
	"/b":      {"/shared"},
	"/shared": nil,
	"/a1":     {"/a2"},
	"/a2":     nil,
	"/solo":   nil,
	"/loop":   {"/loop"},
}

func fetcher(calls *int64) func(string) []string {
	return func(url string) []string {
		atomic.AddInt64(calls, 1)
		return graph[url]
	}
}

func TestHarvestLinks(t *testing.T) {
	cases := []struct {
		name  string
		seeds []string
		depth int
		want  []string
	}{
		{"depth_one_visits_seed_only", []string{"/"}, 1, []string{"/"}},
		{"depth_two", []string{"/"}, 2, []string{"/", "/a", "/b"}},
		{"depth_three_dedupes_diamond", []string{"/"}, 3,
			[]string{"/", "/a", "/a1", "/b", "/shared"}},
		{"depth_beyond_graph", []string{"/a1"}, 9, []string{"/a1", "/a2"}},
		{"self_link_is_not_revisited", []string{"/loop"}, 5, []string{"/loop"}},
		{"multiple_seeds", []string{"/solo", "/a1"}, 2, []string{"/a1", "/a2", "/solo"}},
		{"duplicate_seeds", []string{"/solo", "/solo"}, 2, []string{"/solo"}},
		{"zero_depth", []string{"/"}, 0, []string{}},
		{"no_seeds", nil, 3, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := HarvestLinks(tc.seeds, tc.depth, fetcher(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("HarvestLinks(%v, %d) = %v, want %v", tc.seeds, tc.depth, got, tc.want)
			}
			if calls != int64(len(tc.want)) {
				t.Errorf("fetch called %d times, want %d (one per visited page)", calls, len(tc.want))
			}
		})
	}
}
