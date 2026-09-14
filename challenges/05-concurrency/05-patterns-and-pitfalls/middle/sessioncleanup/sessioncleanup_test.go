package sessioncleanup

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var (
	errScan   = errors.New("shard unreadable")
	errDelete = errors.New("session locked")
)

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// scan reports two expired sessions per shard and fails for "bad-" shards.
func scan(_ context.Context, shard string) ([]string, error) {
	if strings.HasPrefix(shard, "bad") {
		return nil, errScan
	}
	if strings.HasPrefix(shard, "clean") {
		return nil, nil
	}
	return []string{shard + "/a", shard + "/b"}, nil
}

// del fails for any session ID containing "locked".
func del(_ context.Context, session string) error {
	if strings.Contains(session, "locked") {
		return errDelete
	}
	return nil
}

func TestSweepSessions(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name     string
		ctx      context.Context
		shards   []string
		scanners int
		deleters int
		want     CleanupReport
		wantErr  error
	}{
		{"one_shard", live, []string{"s1"}, 2, 2,
			CleanupReport{Scanned: 2, Deleted: []string{"s1/a", "s1/b"}}, nil},
		{"two_shards_sorted", live, []string{"s2", "s1"}, 2, 3,
			CleanupReport{Scanned: 4, Deleted: []string{"s1/a", "s1/b", "s2/a", "s2/b"}}, nil},
		{"nothing_expired", live, []string{"clean-1", "clean-2"}, 2, 2,
			CleanupReport{Scanned: 0, Deleted: []string{}}, nil},
		{"pool_sizes_floored", live, []string{"s1"}, 0, 0,
			CleanupReport{Scanned: 2, Deleted: []string{"s1/a", "s1/b"}}, nil},
		{"unreadable_shard", live, []string{"s1", "bad-s2"}, 2, 2, CleanupReport{}, errScan},
		{"locked_session", live, []string{"locked-s"}, 2, 2, CleanupReport{}, errDelete},
		{"no_shards", live, nil, 2, 2, CleanupReport{Scanned: 0, Deleted: []string{}}, nil},
		{"sweep_cancelled", cancelled(), []string{"s1"}, 2, 2, CleanupReport{}, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SweepSessions(tc.ctx, tc.shards, tc.scanners, tc.deleters, scan, del)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SweepSessions() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if !reflect.DeepEqual(got, CleanupReport{}) {
					t.Fatalf("SweepSessions() = %+v, want a zero report on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SweepSessions() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSweepSessionsDeletesEverythingScanned(t *testing.T) {
	const n = 400

	shards := make([]string, n)
	for i := range shards {
		shards[i] = "shard-" + strconv.Itoa(i)
	}

	var scans, deletes atomic.Int64
	got, err := SweepSessions(context.Background(), shards, 5, 9,
		func(ctx context.Context, shard string) ([]string, error) {
			scans.Add(1)
			return scan(ctx, shard)
		},
		func(ctx context.Context, session string) error {
			deletes.Add(1)
			return del(ctx, session)
		})
	if err != nil {
		t.Fatalf("SweepSessions() error = %v", err)
	}
	if scans.Load() != n {
		t.Errorf("scan called %d times, want %d", scans.Load(), n)
	}
	if deletes.Load() != int64(2*n) {
		t.Errorf("del called %d times, want %d", deletes.Load(), 2*n)
	}
	if got.Scanned != 2*n || len(got.Deleted) != 2*n {
		t.Fatalf("report = {Scanned:%d Deleted:%d}, want %d each", got.Scanned, len(got.Deleted), 2*n)
	}
	for i := 1; i < len(got.Deleted); i++ {
		if got.Deleted[i-1] > got.Deleted[i] {
			t.Fatalf("deleted not sorted: %q before %q", got.Deleted[i-1], got.Deleted[i])
		}
	}
}
