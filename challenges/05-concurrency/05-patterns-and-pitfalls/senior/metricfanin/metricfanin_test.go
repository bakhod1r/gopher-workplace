package metricfanin

import (
	"reflect"
	"sort"
	"strconv"
	"testing"
	"time"
)

func render(shard string, value int) string { return shard + "=" + strconv.Itoa(value) }

// merge runs MergeShardStats with a bound so a wedged fan-in fails the test
// instead of hanging until the timeout kills the binary.
func merge(t *testing.T, shards map[string][]int) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = MergeShardStats(shards, render)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("MergeShardStats did not return within 5s")
		return nil
	}
}

func TestMergeShardStats(t *testing.T) {
	cases := []struct {
		name   string
		shards map[string][]int
		want   []string
	}{
		{"one_shard_many_samples", map[string][]int{"a": {1, 2, 3}},
			[]string{"a=1", "a=2", "a=3"}},
		{"two_shards_one_sample", map[string][]int{"a": {1}, "b": {2}},
			[]string{"a=1", "b=2"}},
		{"uneven_shards", map[string][]int{"a": {1, 2}, "b": {5}},
			[]string{"a=1", "a=2", "b=5"}},
		{"empty_shard_contributes_nothing", map[string][]int{"a": {}, "b": {7}},
			[]string{"b=7"}},
		{"no_shards", nil, []string{}},
		{"single_sample", map[string][]int{"solo": {9}}, []string{"solo=9"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := merge(t, tc.shards)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("MergeShardStats() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMergeShardStatsLosesNoSample(t *testing.T) {
	const nShards, perShard = 8, 50

	shards := make(map[string][]int, nShards)
	var want []string
	for s := 0; s < nShards; s++ {
		name := "shard-" + strconv.Itoa(s)
		values := make([]int, perShard)
		for i := range values {
			values[i] = i
			want = append(want, render(name, i))
		}
		shards[name] = values
	}
	sort.Strings(want)

	got := merge(t, shards)
	if len(got) != len(want) {
		t.Fatalf("merged %d samples, want %d — the fan-in stopped before its sources did", len(got), len(want))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("merged samples do not match the sources")
	}
}
