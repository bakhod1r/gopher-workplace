package snapshotquorum

import (
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
)

// reader returns a stable checksum per snapshot, except for snapshots listed in
// torn, where replica 1 disagrees with everybody else.
func reader(torn []string, calls *int64) func(string, int) string {
	set := map[string]bool{}
	for _, s := range torn {
		set[s] = true
	}
	return func(snapshot string, replica int) string {
		atomic.AddInt64(calls, 1)
		if set[snapshot] && replica == 1 {
			return fmt.Sprintf("sum(%s)-torn", snapshot)
		}
		return fmt.Sprintf("sum(%s)", snapshot)
	}
}

func TestDivergedSnapshots(t *testing.T) {
	cases := []struct {
		name      string
		snapshots []string
		replicas  int
		torn      []string
		want      []string
	}{
		{"all_agree", []string{"snap-1", "snap-2"}, 3, nil, []string{}},
		{"one_diverged", []string{"snap-1", "snap-2"}, 3, []string{"snap-2"}, []string{"snap-2"}},
		{"result_sorted", []string{"z-snap", "a-snap"}, 2, []string{"z-snap", "a-snap"},
			[]string{"a-snap", "z-snap"}},
		{"single_replica_always_agrees", []string{"snap-1"}, 1, []string{"snap-1"}, []string{}},
		{"all_diverged", []string{"snap-1"}, 4, []string{"snap-1"}, []string{"snap-1"}},
		{"zero_replicas_reads_nothing", []string{"snap-1"}, 0, []string{"snap-1"}, []string{}},
		{"no_snapshots", nil, 3, nil, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := DivergedSnapshots(tc.snapshots, tc.replicas, reader(tc.torn, &calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("DivergedSnapshots(%v, %d) = %v, want %v", tc.snapshots, tc.replicas, got, tc.want)
			}
			want := int64(len(tc.snapshots) * tc.replicas)
			if tc.replicas < 0 {
				want = 0
			}
			if calls != want {
				t.Errorf("read called %d times, want %d", calls, want)
			}
		})
	}
}
