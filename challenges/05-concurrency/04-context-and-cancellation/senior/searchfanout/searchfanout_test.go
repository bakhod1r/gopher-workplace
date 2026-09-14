package searchfanout

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var (
	errShardDown  = errors.New("shard unavailable")
	errNotStopped = errors.New("shard was never cancelled")
)

// waitLimit bounds every wait: running out is reported as a failure rather
// than left to hang.
const waitLimit = 2 * time.Second

func healthy(shard int) QueryShard {
	return func(ctx context.Context, i int) ([]string, error) {
		return []string{fmt.Sprintf("hit-%d", shard)}, nil
	}
}

func down() QueryShard {
	return func(ctx context.Context, i int) ([]string, error) {
		return nil, errShardDown
	}
}

// scanning models a shard doing a long scan: it stops only when the fan-out
// context is cancelled, and reports the reason it saw.
func scanning(observed chan<- error) QueryShard {
	return func(ctx context.Context, i int) ([]string, error) {
		select {
		case <-ctx.Done():
			observed <- ctx.Err()
			return nil, ctx.Err()
		case <-time.After(waitLimit):
			observed <- errNotStopped
			return nil, errNotStopped
		}
	}
}

func TestSearchShards(t *testing.T) {
	observed := make(chan error, 8)

	cases := []struct {
		name         string
		shards       []QueryShard
		want         []string
		wantErr      error
		wantObserved int
	}{
		{"empty_index", nil, nil, ErrNoShards, 0},
		{"single_shard", []QueryShard{healthy(0)}, []string{"hit-0"}, nil, 0},
		{"all_shards_answer", []QueryShard{healthy(0), healthy(1), healthy(2)},
			[]string{"hit-0", "hit-1", "hit-2"}, nil, 0},
		{"failure_cancels_the_scanners", []QueryShard{down(), scanning(observed), scanning(observed)},
			nil, errShardDown, 2},
		{"failure_after_a_good_shard", []QueryShard{healthy(0), down(), scanning(observed)},
			nil, errShardDown, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SearchShards(context.Background(), tc.shards)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SearchShards() error = %v, want %v", err, tc.wantErr)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("SearchShards() = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("hit[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
			for i := 0; i < tc.wantObserved; i++ {
				if reason := <-observed; !errors.Is(reason, context.Canceled) {
					t.Errorf("scanning shard %d stopped with %v, want %v", i, reason, context.Canceled)
				}
			}
		})
	}
}
