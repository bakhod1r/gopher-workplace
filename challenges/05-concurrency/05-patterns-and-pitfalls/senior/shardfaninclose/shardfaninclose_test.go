package shardfaninclose

import (
	"reflect"
	"sort"
	"strconv"
	"testing"
	"time"
)

func render(shard string, value int) string { return shard + "=" + strconv.Itoa(value) }

// collect runs CollectSamples with a bound so a wedged fan-in fails the test
// instead of hanging until the timeout kills the binary.
func collect(t *testing.T, shards map[string][]int) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = CollectSamples(shards, render)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("CollectSamples did not return within 5s")
		return nil
	}
}

func TestCollectSamples(t *testing.T) {
	cases := []struct {
		name   string
		shards map[string][]int
		want   []string
	}{
		{"one_shard", map[string][]int{"a": {1, 2}}, []string{"a=1", "a=2"}},
		{"two_shards", map[string][]int{"a": {1}, "b": {2}}, []string{"a=1", "b=2"}},
		{"uneven", map[string][]int{"a": {1, 2, 3}, "b": {9}}, []string{"a=1", "a=2", "a=3", "b=9"}},
		{"empty_shard", map[string][]int{"a": {}, "b": {4}}, []string{"b=4"}},
		{"no_shards", nil, []string{}},
		{"single_sample", map[string][]int{"solo": {7}}, []string{"solo=7"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := collect(t, tc.shards)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("CollectSamples() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestCollectSamplesWaitsForEveryReader drives enough shards and samples that
// closing the merged channel too early is fatal rather than lucky.
func TestCollectSamplesWaitsForEveryReader(t *testing.T) {
	const nShards, perShard = 16, 200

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

	got := collect(t, shards)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("collected %d samples, want %d — the merged channel was closed before the readers finished",
			len(got), len(want))
	}
}
