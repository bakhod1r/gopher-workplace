package shardaggregate

import (
	"fmt"
	"testing"
)

const (
	shardCount   = 2_000
	keysPerShard = 50
	workerCount  = 8
)

// rows gives every shard the same key space, so the expected total for each key
// is simply the number of shards.
func rows(shard int) map[string]int {
	out := make(map[string]int, keysPerShard)
	for k := 0; k < keysPerShard; k++ {
		out[fmt.Sprintf("key-%02d", k)] = 1
	}
	return out
}

func TestAggregate(t *testing.T) {
	cases := []struct {
		name    string
		shards  int
		workers int
	}{
		{"single_shard", 1, 4},
		{"no_shards", 0, 4},
		{"one_worker", 64, 1},
		{"more_workers_than_shards", 4, 32},
		{"contended", shardCount, workerCount},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total := Aggregate(tc.shards, tc.workers, rows)

			if tc.shards == 0 {
				if len(total) != 0 {
					t.Fatalf("Aggregate() = %v, want an empty map", total)
				}
				return
			}
			if len(total) != keysPerShard {
				t.Fatalf("Aggregate() returned %d keys, want %d", len(total), keysPerShard)
			}
			for k := 0; k < keysPerShard; k++ {
				key := fmt.Sprintf("key-%02d", k)
				if got := total[key]; got != tc.shards {
					t.Fatalf("total[%q] = %d, want %d — merged counts were lost", key, got, tc.shards)
				}
			}
		})
	}
}
