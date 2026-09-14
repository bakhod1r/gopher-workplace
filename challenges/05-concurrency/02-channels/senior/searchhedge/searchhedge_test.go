package searchhedge

import (
	"reflect"
	"testing"
	"time"
)

// slowShards builds a query func where the named shard answers immediately and
// every other shard blocks until it is cancelled, reporting that it was.
func slowShards(fast string, cancelled chan<- string) func(string, <-chan struct{}) string {
	return func(shard string, done <-chan struct{}) string {
		if shard == fast {
			return "hit-" + shard
		}
		select {
		case <-done:
			cancelled <- shard
			return ""
		case <-time.After(3 * time.Second):
			return "leaked-" + shard
		}
	}
}

func TestSlowShardsAreCancelled(t *testing.T) {
	cancelled := make(chan string, 4)

	found := SearchShards([]string{"a", "b", "c"}, 1, slowShards("a", cancelled))
	if !reflect.DeepEqual(found, []string{"hit-a"}) {
		t.Fatalf("SearchShards = %v, want [hit-a]", found)
	}

	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		select {
		case shard := <-cancelled:
			seen[shard] = true
		case <-time.After(3 * time.Second):
			t.Fatalf("only %v were cancelled: the losing shards were left running", seen)
		}
	}
	if !seen["b"] || !seen["c"] {
		t.Errorf("cancelled = %v, want both b and c", seen)
	}
}

func TestSearchShards(t *testing.T) {
	instant := func(shard string, _ <-chan struct{}) string { return "hit-" + shard }

	cases := []struct {
		name   string
		shards []string
		want   int
		hits   int
	}{
		{"one_of_three", []string{"a", "b", "c"}, 1, 1},
		{"two_of_three", []string{"a", "b", "c"}, 2, 2},
		{"want_more_than_shards", []string{"a"}, 5, 1},
		{"no_shards", nil, 2, 0},
		{"want_zero", []string{"a"}, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SearchShards(tc.shards, tc.want, instant)
			if len(got) != tc.hits {
				t.Errorf("SearchShards = %v, want %d hits", got, tc.hits)
			}
			for _, hit := range got {
				if hit == "" {
					t.Errorf("SearchShards = %v, want no empty hits", got)
				}
			}
		})
	}
}

func TestCancellationHappensEvenWhenEveryShardIsFast(t *testing.T) {
	cancelled := make(chan string, 8)
	query := func(shard string, done <-chan struct{}) string {
		if shard == "a" {
			return "hit-a"
		}
		select {
		case <-done:
			cancelled <- shard
			return ""
		case <-time.After(3 * time.Second):
			return "leaked-" + shard
		}
	}

	if got := SearchShards([]string{"a", "b"}, 1, query); !reflect.DeepEqual(got, []string{"hit-a"}) {
		t.Fatalf("SearchShards = %v, want [hit-a]", got)
	}

	select {
	case shard := <-cancelled:
		if shard != "b" {
			t.Errorf("cancelled %q, want b", shard)
		}
	case <-time.After(3 * time.Second):
		t.Error("shard b was never cancelled: the query goroutine leaked")
	}
}
