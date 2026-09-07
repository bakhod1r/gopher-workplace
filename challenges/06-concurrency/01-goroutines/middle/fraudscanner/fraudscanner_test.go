package fraudscanner

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// model flags any amount over 500 as suspicious.
func model(calls *int64) func(int) int {
	return func(amount int) int {
		atomic.AddInt64(calls, 1)
		if amount > 500 {
			return amount - 500
		}
		return 0
	}
}

func TestFlagSuspicious(t *testing.T) {
	cases := []struct {
		name    string
		amounts []int
		shards  int
		want    []int
	}{
		{"one_flagged", []int{10, 900, 20}, 2, []int{900}},
		{"none_flagged", []int{10, 20}, 2, []int{}},
		{"order_preserved_across_shards", []int{900, 10, 800, 20, 700}, 2, []int{900, 800, 700}},
		{"all_flagged", []int{600, 700}, 2, []int{600, 700}},
		{"single_shard", []int{900, 10, 800}, 1, []int{900, 800}},
		{"more_shards_than_amounts", []int{900}, 8, []int{900}},
		{"shards_zero_defaults_to_one", []int{900, 10}, 0, []int{900}},
		{"no_amounts", nil, 4, []int{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := FlagSuspicious(tc.amounts, tc.shards, model(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("FlagSuspicious(%v, %d) = %v, want %v", tc.amounts, tc.shards, got, tc.want)
			}
			if calls != int64(len(tc.amounts)) {
				t.Errorf("score called %d times, want %d", calls, len(tc.amounts))
			}
		})
	}
}
