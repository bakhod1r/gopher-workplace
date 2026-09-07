package settleerror

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errSettle = errors.New("acquirer declined settlement")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// settle fails for any payment starting with "bad".
func settle(_ context.Context, payment string) (string, error) {
	if strings.HasPrefix(payment, "bad") {
		return "", errSettle
	}
	return "stl:" + payment, nil
}

func TestSettleBatch(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name     string
		ctx      context.Context
		payments []string
		workers  int
		want     []string
		wantErr  error
	}{
		{"two_payments", live, []string{"a", "b"}, 2, []string{"stl:a", "stl:b"}, nil},
		{"order_preserved", live, []string{"z", "a", "m"}, 3, []string{"stl:z", "stl:a", "stl:m"}, nil},
		{"single_worker", live, []string{"p", "q"}, 1, []string{"stl:p", "stl:q"}, nil},
		{"one_declined", live, []string{"a", "bad-b", "c"}, 3, nil, errSettle},
		{"all_declined", live, []string{"bad-a", "bad-b"}, 2, nil, errSettle},
		{"empty_batch", live, nil, 2, nil, nil},
		{"batch_cancelled", cancelled(), []string{"a"}, 2, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SettleBatch(tc.ctx, tc.payments, tc.workers, settle)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SettleBatch() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("SettleBatch() = %v, want nil receipts on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SettleBatch() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestSettleBatchStopsAfterADecline checks that a declined payment does not
// just disappear: the batch reports it, and the pool stops settling.
func TestSettleBatchStopsAfterADecline(t *testing.T) {
	const n = 600

	payments := make([]string, n)
	for i := range payments {
		payments[i] = "p" + strconv.Itoa(i)
	}
	payments[0] = "bad-first"

	var calls atomic.Int64
	got, err := SettleBatch(context.Background(), payments, 4, func(ctx context.Context, p string) (string, error) {
		calls.Add(1)
		return settle(ctx, p)
	})

	if !errors.Is(err, errSettle) {
		t.Fatalf("SettleBatch() error = %v, want %v — a declined payment must not be swallowed", err, errSettle)
	}
	if got != nil {
		t.Fatalf("SettleBatch() = %v, want nil receipts on error", got)
	}
	if calls.Load() == int64(n) {
		t.Errorf("settle called for all %d payments, want the pool to stop after the decline", n)
	}
}
