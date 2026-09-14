package dnspropagation

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// resolverSet reports a record as propagated unless the pair is listed stale.
func resolverSet(stalePairs []string, calls *int64) func(string, string) bool {
	set := map[string]bool{}
	for _, p := range stalePairs {
		set[p] = true
	}
	return func(resolver, record string) bool {
		atomic.AddInt64(calls, 1)
		return !set[resolver+"/"+record]
	}
}

func TestCheckPropagation(t *testing.T) {
	cases := []struct {
		name          string
		resolvers     []string
		records       []string
		stalePairs    []string
		wantConverged bool
		wantStale     []string
	}{
		{"fully_propagated", []string{"8.8.8.8", "1.1.1.1"}, []string{"api", "www"}, nil, true, []string{}},
		{"one_stale_pair", []string{"8.8.8.8", "1.1.1.1"}, []string{"api"},
			[]string{"1.1.1.1/api"}, false, []string{"1.1.1.1/api"}},
		{"stale_sorted", []string{"9.9.9.9", "1.1.1.1"}, []string{"www", "api"},
			[]string{"9.9.9.9/www", "1.1.1.1/api"}, false, []string{"1.1.1.1/api", "9.9.9.9/www"}},
		{"one_resolver_all_stale", []string{"1.1.1.1"}, []string{"api", "www"},
			[]string{"1.1.1.1/api", "1.1.1.1/www"}, false, []string{"1.1.1.1/api", "1.1.1.1/www"}},
		{"no_records", []string{"8.8.8.8"}, nil, nil, true, []string{}},
		{"no_resolvers", nil, []string{"api"}, nil, true, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			converged, stale := CheckPropagation(tc.resolvers, tc.records, resolverSet(tc.stalePairs, &calls))
			if converged != tc.wantConverged {
				t.Errorf("converged = %v, want %v", converged, tc.wantConverged)
			}
			if !reflect.DeepEqual(stale, tc.wantStale) {
				t.Errorf("stale = %v, want %v", stale, tc.wantStale)
			}
			if want := int64(len(tc.resolvers) * len(tc.records)); calls != want {
				t.Errorf("lookup called %d times, want %d", calls, want)
			}
		})
	}
}
