package scattergather

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errShard = errors.New("shard unavailable")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// search returns two hits per shard and fails for any shard starting with "bad".
func search(_ context.Context, shard, query string) ([]string, error) {
	if strings.HasPrefix(shard, "bad") {
		return nil, errShard
	}
	if strings.HasPrefix(shard, "empty") {
		return nil, nil
	}
	return []string{shard + "/" + query + "/1", shard + "/" + query + "/2"}, nil
}

func TestSearchIndex(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		shards  []string
		want    []string
		wantErr error
	}{
		{"two_shards", live, []string{"s2", "s1"},
			[]string{"s1/go/1", "s1/go/2", "s2/go/1", "s2/go/2"}, nil},
		{"single_shard", live, []string{"s1"},
			[]string{"s1/go/1", "s1/go/2"}, nil},
		{"empty_shard_contributes_nothing", live, []string{"empty-a", "s1"},
			[]string{"s1/go/1", "s1/go/2"}, nil},
		{"every_shard_empty", live, []string{"empty-a", "empty-b"}, []string{}, nil},
		{"shard_down", live, []string{"s1", "bad-s2"}, nil, errShard},
		{"no_shards", live, nil, []string{}, nil},
		{"query_abandoned", cancelled(), []string{"s1"}, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SearchIndex(tc.ctx, "go", tc.shards, search)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SearchIndex() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("SearchIndex() = %v, want nil hits on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SearchIndex() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSearchIndexMergesEveryShard(t *testing.T) {
	const n = 64

	shards := make([]string, n)
	var want []string
	for i := range shards {
		shards[i] = "shard-" + strconv.Itoa(i)
		want = append(want, shards[i]+"/go/1", shards[i]+"/go/2")
	}
	sort.Strings(want)

	var calls atomic.Int64
	got, err := SearchIndex(context.Background(), "go", shards, func(ctx context.Context, shard, query string) ([]string, error) {
		calls.Add(1)
		return search(ctx, shard, query)
	})
	if err != nil {
		t.Fatalf("SearchIndex() error = %v", err)
	}
	if calls.Load() != n {
		t.Errorf("search called %d times, want %d — every shard is queried once", calls.Load(), n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SearchIndex() returned %d hits, want %d merged and sorted", len(got), len(want))
	}
}
