package invoicebatcher

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
)

var errPost = errors.New("ledger rejected batch")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func invoices(ids ...string) []Invoice {
	out := make([]Invoice, 0, len(ids))
	for i, id := range ids {
		out = append(out, Invoice{ID: id, Cents: (i + 1) * 100})
	}
	return out
}

// post rejects any batch containing an invoice whose ID starts with "bad".
func post(_ context.Context, batch []Invoice) ([]string, error) {
	ids := make([]string, 0, len(batch))
	for _, in := range batch {
		if strings.HasPrefix(in.ID, "bad") {
			return nil, errPost
		}
		ids = append(ids, "posted:"+in.ID)
	}
	return ids, nil
}

func TestPostBatches(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name     string
		ctx      context.Context
		invoices []Invoice
		size     int
		want     []string
		wantErr  error
	}{
		{"two_per_batch", live, invoices("a", "b", "c", "d", "e"), 2,
			[]string{"posted:a", "posted:b", "posted:c", "posted:d", "posted:e"}, nil},
		{"exact_multiple", live, invoices("a", "b", "c", "d"), 2,
			[]string{"posted:a", "posted:b", "posted:c", "posted:d"}, nil},
		{"single_batch", live, invoices("a", "b", "c"), 0,
			[]string{"posted:a", "posted:b", "posted:c"}, nil},
		{"size_above_count", live, invoices("a", "b"), 9,
			[]string{"posted:a", "posted:b"}, nil},
		{"one_per_batch", live, invoices("z", "y", "x"), 1,
			[]string{"posted:z", "posted:y", "posted:x"}, nil},
		{"rejected_batch", live, invoices("a", "bad-1", "c"), 2, nil, errPost},
		{"empty_run", live, nil, 3, nil, nil},
		{"ledger_closed", cancelled(), invoices("a", "b"), 2, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PostBatches(tc.ctx, tc.invoices, tc.size, post)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PostBatches() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("PostBatches() = %v, want nil results on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("PostBatches() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPostBatchesGroupsBySize(t *testing.T) {
	var mu sync.Mutex
	var sizes []int

	recording := func(ctx context.Context, batch []Invoice) ([]string, error) {
		mu.Lock()
		sizes = append(sizes, len(batch))
		mu.Unlock()
		return post(ctx, batch)
	}

	got, err := PostBatches(context.Background(), invoices("a", "b", "c", "d", "e"), 2, recording)
	if err != nil {
		t.Fatalf("PostBatches() error = %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("got %d receipts, want 5", len(got))
	}

	mu.Lock()
	defer mu.Unlock()
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	if !reflect.DeepEqual(sizes, []int{2, 2, 1}) {
		t.Errorf("batch sizes = %v, want [2 2 1]", sizes)
	}
}
