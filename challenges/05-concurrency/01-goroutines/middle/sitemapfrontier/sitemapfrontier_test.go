package sitemapfrontier

import (
	"reflect"
	"sync/atomic"
	"testing"
)

var site = map[string][]string{
	"/":    {"/a", "/b"},
	"/a":   {"/a1"},
	"/b":   nil,
	"/a1":  {"/deep"},
	"/p":   {"/s"},
	"/q":   {"/s"},
	"/s":   nil,
	"/x":   nil,
	"/dup": {"/x", "/x"},
}

func expander(calls *int64) func(string) []string {
	return func(url string) []string {
		atomic.AddInt64(calls, 1)
		return site[url]
	}
}

func TestExpandFrontier(t *testing.T) {
	cases := []struct {
		name  string
		roots []string
		want  []string
	}{
		{"leaf_root", []string{"/x"}, []string{"/x"}},
		{"two_levels", []string{"/"}, []string{"/", "/a", "/a1", "/b"}},
		{"grandchild_not_expanded", []string{"/a"}, []string{"/a", "/a1", "/deep"}},
		{"shared_child_deduped", []string{"/p", "/q"}, []string{"/p", "/q", "/s"}},
		{"duplicate_children_deduped", []string{"/dup"}, []string{"/dup", "/x"}},
		{"duplicate_roots", []string{"/x", "/x"}, []string{"/x"}},
		{"no_roots", nil, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := ExpandFrontier(tc.roots, expander(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ExpandFrontier(%v) = %v, want %v", tc.roots, got, tc.want)
			}
			want := int64(len(tc.roots))
			for _, r := range tc.roots {
				want += int64(len(site[r]))
			}
			if calls != want {
				t.Errorf("expand called %d times, want %d", calls, want)
			}
		})
	}
}
