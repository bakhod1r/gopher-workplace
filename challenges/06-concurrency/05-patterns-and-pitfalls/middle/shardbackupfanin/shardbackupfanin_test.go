package shardbackupfanin

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errUpload = errors.New("cold storage rejected shard")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// upload fails for any shard whose name starts with "corrupt".
func upload(_ context.Context, shard string) (int, error) {
	if strings.HasPrefix(shard, "corrupt") {
		return 0, errUpload
	}
	return len(shard) * 10, nil
}

func want(pairs ...any) []ShardUpload {
	out := make([]ShardUpload, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, ShardUpload{Shard: pairs[i].(string), Bytes: pairs[i+1].(int)})
	}
	return out
}

func TestBackupShards(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		shards  []string
		workers int
		want    []ShardUpload
		wantErr error
	}{
		{"two_workers", live, []string{"users", "orders"}, 2,
			want("orders", 60, "users", 50), nil},
		{"sorted_not_scheduled", live, []string{"zeta", "alpha", "mid"}, 3,
			want("alpha", 50, "mid", 30, "zeta", 40), nil},
		{"single_worker", live, []string{"a", "bb"}, 1,
			want("a", 10, "bb", 20), nil},
		{"more_workers_than_shards", live, []string{"solo"}, 8,
			want("solo", 40), nil},
		{"worker_count_floored", live, []string{"one", "two"}, 0,
			want("one", 30, "two", 30), nil},
		{"corrupt_shard", live, []string{"users", "corrupt-9", "orders"}, 3, nil, errUpload},
		{"nothing_to_back_up", live, nil, 2, nil, nil},
		{"window_closed", cancelled(), []string{"users"}, 2, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BackupShards(tc.ctx, tc.shards, tc.workers, upload)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("BackupShards() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("BackupShards() = %v, want nil results on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BackupShards() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBackupShardsUploadsEachShardOnce(t *testing.T) {
	const n = 120
	shards := make([]string, n)
	for i := range shards {
		shards[i] = "shard-" + strconv.Itoa(i)
	}

	var calls atomic.Int64
	got, err := BackupShards(context.Background(), shards, 7, func(ctx context.Context, s string) (int, error) {
		calls.Add(1)
		return upload(ctx, s)
	})
	if err != nil {
		t.Fatalf("BackupShards() error = %v", err)
	}
	if len(got) != n {
		t.Fatalf("got %d uploads, want %d", len(got), n)
	}
	if calls.Load() != int64(n) {
		t.Errorf("upload called %d times, want %d", calls.Load(), n)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].Shard > got[i].Shard {
			t.Fatalf("results not sorted by shard: %q before %q", got[i-1].Shard, got[i].Shard)
		}
	}
}
