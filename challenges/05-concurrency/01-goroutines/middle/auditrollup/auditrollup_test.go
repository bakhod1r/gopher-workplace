package auditrollup

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// classifier maps an audit event to its outcome bucket.
func classifier(calls *int64) func(string) string {
	return func(event string) string {
		atomic.AddInt64(calls, 1)
		switch event {
		case "login", "logout":
			return "ok"
		case "denied":
			return "denied"
		default:
			return "unknown"
		}
	}
}

func TestRollUp(t *testing.T) {
	cases := []struct {
		name   string
		events []string
		shards int
		want   map[string]int
	}{
		{"one_bucket", []string{"login", "logout"}, 2, map[string]int{"ok": 2}},
		{"two_buckets", []string{"login", "denied", "logout"}, 2, map[string]int{"ok": 2, "denied": 1}},
		{"single_shard", []string{"login", "denied"}, 1, map[string]int{"ok": 1, "denied": 1}},
		{"more_shards_than_events", []string{"denied"}, 8, map[string]int{"denied": 1}},
		{"uneven_split", []string{"login", "login", "denied", "boom", "logout"}, 2,
			map[string]int{"ok": 3, "denied": 1, "unknown": 1}},
		{"shards_zero_defaults_to_one", []string{"boom", "boom"}, 0, map[string]int{"unknown": 2}},
		{"no_events", nil, 4, map[string]int{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := RollUp(tc.events, tc.shards, classifier(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("RollUp(%v, %d) = %v, want %v", tc.events, tc.shards, got, tc.want)
			}
			if calls != int64(len(tc.events)) {
				t.Errorf("classify called %d times, want %d", calls, len(tc.events))
			}
		})
	}
}
