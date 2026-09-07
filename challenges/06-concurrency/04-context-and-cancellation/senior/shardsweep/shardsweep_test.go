package shardsweep

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errShardLocked = errors.New("shard locked by another sweep")

func shards(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("shard-%d", i)
	}
	return out
}

func liveSweep() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedSweep() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredSweep() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// task reports its context error first, like a real shard client, locks the
// shard named in lockedAt, and otherwise touches ten rows.
func task(lockedAt string, seen *[]string, deadlines *int) VisitShard {
	return func(ctx context.Context, shard string) (int, error) {
		*seen = append(*seen, shard)
		if _, ok := ctx.Deadline(); ok {
			*deadlines++
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if shard == lockedAt {
			return 0, errShardLocked
		}
		return 10, nil
	}
}

func TestSweepShards(t *testing.T) {
	cases := []struct {
		name      string
		sweep     func() (context.Context, context.CancelFunc)
		shards    []string
		lockedAt  string
		wantRows  int
		wantErr   error
		wantCalls int
	}{
		{"all_shards", liveSweep, shards(3), "", 30, nil, 3},
		{"single_shard", liveSweep, shards(1), "", 10, nil, 1},
		{"no_shards", liveSweep, nil, "", 0, nil, 0},
		{"shard_locked", liveSweep, shards(4), "shard-2", 20, errShardLocked, 3},
		{"sweep_abandoned", abandonedSweep, shards(3), "", 0, context.Canceled, 1},
		{"sweep_expired", expiredSweep, shards(3), "", 0, context.DeadlineExceeded, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.sweep()
			defer cancel()

			var seen []string
			deadlines := 0
			rows, err := SweepShards(ctx, tc.shards, time.Hour, task(tc.lockedAt, &seen, &deadlines))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SweepShards() error = %v, want %v", err, tc.wantErr)
			}
			if rows != tc.wantRows {
				t.Errorf("SweepShards() rows = %d, want %d", rows, tc.wantRows)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("task called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
			if deadlines != len(seen) {
				t.Errorf("%d of %d shards saw a budget deadline, want all of them", deadlines, len(seen))
			}
		})
	}
}
