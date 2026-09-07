package searchreindex

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errIndex = errors.New("analyzer rejected document")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// index fails for any document ID starting with "bad" and otherwise reports
// ten bytes per character.
func index(_ context.Context, doc string) (int, error) {
	if strings.HasPrefix(doc, "bad") {
		return 0, errIndex
	}
	return len(doc) * 10, nil
}

func TestRebuildIndex(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		docs    []string
		limit   int
		want    IndexStats
		wantErr error
	}{
		{"two_docs", live, []string{"a", "bb"}, 2, IndexStats{Documents: 2, Bytes: 30}, nil},
		{"serial", live, []string{"aaa", "b"}, 1, IndexStats{Documents: 2, Bytes: 40}, nil},
		{"limit_above_count", live, []string{"abcd"}, 9, IndexStats{Documents: 1, Bytes: 40}, nil},
		{"limit_floored", live, []string{"ab", "cd"}, 0, IndexStats{Documents: 2, Bytes: 40}, nil},
		{"empty_corpus", live, nil, 4, IndexStats{}, nil},
		{"rejected_document", live, []string{"a", "bad-7", "c"}, 3, IndexStats{}, errIndex},
		{"rebuild_aborted", cancelled(), []string{"a"}, 2, IndexStats{}, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RebuildIndex(tc.ctx, tc.docs, tc.limit, index)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RebuildIndex() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("RebuildIndex() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRebuildIndexTotalsAreExact(t *testing.T) {
	const n = 1000
	docs := make([]string, n)
	wantBytes := 0
	for i := range docs {
		docs[i] = "doc-" + strconv.Itoa(i)
		wantBytes += len(docs[i]) * 10
	}

	got, err := RebuildIndex(context.Background(), docs, 12, index)
	if err != nil {
		t.Fatalf("RebuildIndex() error = %v", err)
	}
	if got.Documents != n {
		t.Errorf("Documents = %d, want %d", got.Documents, n)
	}
	if got.Bytes != wantBytes {
		t.Errorf("Bytes = %d, want %d — lost updates mean an unguarded accumulator", got.Bytes, wantBytes)
	}
}

func TestRebuildIndexRespectsLimit(t *testing.T) {
	const n, limit = 500, 5
	docs := make([]string, n)
	for i := range docs {
		docs[i] = "doc-" + strconv.Itoa(i)
	}

	var live, peak atomic.Int64
	if _, err := RebuildIndex(context.Background(), docs, limit, func(context.Context, string) (int, error) {
		cur := live.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		live.Add(-1)
		return 1, nil
	}); err != nil {
		t.Fatalf("RebuildIndex() error = %v", err)
	}

	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrency = %d, want <= %d", p, limit)
	}
}
