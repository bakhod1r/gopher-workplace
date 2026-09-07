package receiptpool

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

var errRender = errors.New("receipt template failed")

// render fails for any order starting with "bad".
func render(_ context.Context, order string) (string, error) {
	if strings.HasPrefix(order, "bad") {
		return "", errRender
	}
	return "pdf:" + order, nil
}

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestRenderReceipts(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		orders  []string
		workers int
		want    []string
		wantErr error
	}{
		{"two_orders", live, []string{"a", "b"}, 2, []string{"pdf:a", "pdf:b"}, nil},
		{"order_preserved", live, []string{"z", "a", "m"}, 3, []string{"pdf:z", "pdf:a", "pdf:m"}, nil},
		{"single_worker", live, []string{"p", "q"}, 1, []string{"pdf:p", "pdf:q"}, nil},
		{"template_failure", live, []string{"a", "bad-b"}, 2, nil, errRender},
		{"empty_batch", live, nil, 2, nil, nil},
		{"checkout_cancelled", cancelled(), []string{"a"}, 2, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderReceipts(tc.ctx, tc.orders, tc.workers, render)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RenderReceipts() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("RenderReceipts() = %v, want nil on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RenderReceipts() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRenderReceiptsLeavesNoWorkersBehind fails a pool that abandons its
// workers mid-flight instead of shutting them down.
func TestRenderReceiptsLeavesNoWorkersBehind(t *testing.T) {
	const n = 400

	orders := make([]string, n)
	for i := range orders {
		orders[i] = "o" + strconv.Itoa(i)
	}
	orders[1] = "bad-order"

	before := runtime.NumGoroutine()

	if _, err := RenderReceipts(context.Background(), orders, 4, render); !errors.Is(err, errRender) {
		t.Fatalf("RenderReceipts() error = %v, want %v", err, errRender)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		runtime.Gosched()
		if runtime.NumGoroutine() <= before+1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("goroutines still running 3s after the error: %d before, %d now — the pool was abandoned, not shut down",
				before, runtime.NumGoroutine())
		}
	}
}
