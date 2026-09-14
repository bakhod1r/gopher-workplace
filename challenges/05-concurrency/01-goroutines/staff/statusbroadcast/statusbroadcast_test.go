package statusbroadcast

import (
	"fmt"
	"slices"
	"testing"
)

func poll(node string) string { return node + ":ok" }

func nodes(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("node-%06d", i)
	}
	return out
}

func check(t *testing.T, got []string, in []string) {
	t.Helper()
	if len(got) != len(in) {
		t.Fatalf("collected %d statuses, want %d", len(got), len(in))
	}
	want := make([]string, len(in))
	for i, node := range in {
		want[i] = poll(node)
	}
	slices.Sort(want)
	sorted := slices.Clone(got)
	slices.Sort(sorted)
	if !slices.Equal(sorted, want) {
		t.Fatalf("collected statuses do not match the node list")
	}
}

func TestCollectStatuses(t *testing.T) {
	cases := []struct {
		name  string
		nodes []string
	}{
		{"empty", nil},
		{"single", nodes(1)},
		{"pair", nodes(2)},
		{"small_fleet", nodes(16)},
		{"odd_count", nodes(37)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			check(t, CollectStatuses(tc.nodes, poll), tc.nodes)
		})
	}
}

// TestCollectStatusesUnderLoad is the graded constraint: every node in a full
// fleet must be collected exactly once. A channel closed by each sender kills
// the process as soon as a second sender arrives.
func TestCollectStatusesUnderLoad(t *testing.T) {
	const n = 50_000
	fleet := nodes(n)
	check(t, CollectStatuses(fleet, poll), fleet)
}
