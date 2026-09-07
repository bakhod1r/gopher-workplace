package eventenrich

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errEnrich = errors.New("enrichment lookup failed")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// enrich fails for any event starting with "bad".
func enrich(_ context.Context, event string) (string, error) {
	if strings.HasPrefix(event, "bad") {
		return "", errEnrich
	}
	return event + "+geo", nil
}

func deliver(record string) string { return "out:" + record }

func TestEnrichStream(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		events  []string
		workers int
		want    []string
		wantErr error
	}{
		{"two_events", live, []string{"a", "b"}, 4,
			[]string{"out:a+geo", "out:b+geo"}, nil},
		{"stream_order_kept", live, []string{"z", "a", "m"}, 8,
			[]string{"out:z+geo", "out:a+geo", "out:m+geo"}, nil},
		{"single_worker", live, []string{"p", "q"}, 1,
			[]string{"out:p+geo", "out:q+geo"}, nil},
		{"worker_count_floored", live, []string{"solo"}, 0,
			[]string{"out:solo+geo"}, nil},
		{"lookup_failure", live, []string{"a", "bad-b", "c"}, 4, nil, errEnrich},
		{"empty_stream", live, nil, 4, nil, nil},
		{"consumer_gone", cancelled(), []string{"a"}, 4, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EnrichStream(tc.ctx, tc.events, tc.workers, enrich, deliver)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("EnrichStream() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("EnrichStream() = %v, want nil records on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("EnrichStream() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEnrichStreamDeliversInStreamOrder(t *testing.T) {
	const n = 700

	events := make([]string, n)
	want := make([]string, n)
	for i := range events {
		events[i] = "ev-" + strconv.Itoa(i)
		want[i] = "out:ev-" + strconv.Itoa(i) + "+geo"
	}

	// deliver is documented to run on a single goroutine, so an unguarded
	// slice here is safe — and the race detector proves the claim.
	var delivered []string
	var enriched atomic.Int64

	got, err := EnrichStream(context.Background(), events, 9, func(ctx context.Context, e string) (string, error) {
		enriched.Add(1)
		return enrich(ctx, e)
	}, func(record string) string {
		delivered = append(delivered, record)
		return deliver(record)
	})
	if err != nil {
		t.Fatalf("EnrichStream() error = %v", err)
	}
	if enriched.Load() != int64(n) {
		t.Errorf("enrich called %d times, want %d", enriched.Load(), n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EnrichStream() returned %d records out of stream order", len(got))
	}
	if len(delivered) != n {
		t.Fatalf("deliver called %d times, want %d", len(delivered), n)
	}
	for i := range delivered {
		if delivered[i] != events[i]+"+geo" {
			t.Fatalf("deliver[%d] = %q, want %q — downstream must see stream order", i, delivered[i], events[i]+"+geo")
		}
	}
}
